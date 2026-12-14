// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"crypto/sha256"
	"encoding/hex"
	"path"
	"strings"
)

// CheckHooks allows only the four known hooks.
func CheckHooks(idx *Index, r *Report) {
	allowed := map[string]bool{
		"pre-commit": true, "post-commit": true, "pre-push": true,
		"commit-msg": true,
	}
	for p := range idx.Paths {
		if !strings.HasPrefix(p, ".githooks/") {
			continue
		}
		rest := strings.TrimPrefix(p, ".githooks/")
		if strings.Contains(rest, "/") || !allowed[rest] {
			r.Fail(p, 0, "an unapproved hook is staged",
				"remove it")
			return
		}
	}
}

// CheckAgentPaths pins every skill and rejects unpinned agent configs.
func CheckAgentPaths(root string, idx *Index, r *Report) {
	pins, err := loadSkillPins(root)
	if err != nil {
		r.Fail(".opencode/skills", 0, err.Error(),
			"restore the skill pins")
		return
	}
	paths := make([]string, 0, len(pins))
	for p := range idx.Paths {
		if isAgentConfig(p) && !isPluginPath(p) {
			r.Fail(p, 0, "an unapproved agent config is staged",
				"remove it")
			return
		}
		if strings.HasPrefix(p, ".opencode/skills/") {
			paths = append(paths, p)
		}
	}
	for p := range pins {
		if !idx.Paths[p] {
			r.Fail(p, 0, "a pinned skill is missing",
				"restore it")
			return
		}
	}
	bodies, err := readBlobs(root, idx, paths)
	if err != nil {
		r.Fail(root, 0, err.Error(), "fix the Git tree")
		return
	}
	for _, p := range paths {
		want, ok := pins[p]
		if !ok {
			r.Fail(p, 0, "an unpinned skill is staged",
				"owner review, then re-pin")
			return
		}
		sum := sha256.Sum256(bodies[p])
		if hex.EncodeToString(sum[:]) != want {
			r.Fail(p, 0, "a pinned skill changed",
				"owner review, then re-pin")
			return
		}
	}
}

func isAgentConfig(p string) bool {
	low := strings.ToLower(p)
	if strings.HasPrefix(low, ".opencode/") &&
		!strings.HasPrefix(low, ".opencode/skills/") {
		return true
	}
	if strings.HasPrefix(low, ".claude/") ||
		strings.HasPrefix(low, ".vscode/") ||
		strings.HasPrefix(low, ".cursor/") ||
		strings.HasPrefix(low, ".windsurf/") ||
		strings.HasPrefix(low, ".continue/") ||
		strings.HasPrefix(low, ".codex/") ||
		strings.HasPrefix(low, ".gemini/") ||
		strings.HasPrefix(low, ".aider") {
		return true
	}
	if low == "opencode.json" || low == "opencode.jsonc" ||
		low == "claude.local.md" || low == ".mcp.json" ||
		low == ".github/copilot-instructions.md" {
		return true
	}
	if path.Base(low) == ".mcp.json" {
		return true
	}
	if strings.Contains(low, "/.claude-plugin/") ||
		strings.Contains(low, ".claude-plugin/") {
		return true
	}
	if strings.HasPrefix(low, ".github/instructions/") ||
		strings.HasPrefix(low, ".github/prompts/") {
		return true
	}
	switch path.Base(low) {
	case "claude.md", "claude.local.md", "agents.md", "gemini.md":
		switch low {
		case "claude.md", "agents.md", "gemini.md":
		default:
			return true
		}
	}
	if strings.HasPrefix(low, "plugins/claude-leviathan/") {
		for _, pre := range []string{
			"plugins/claude-leviathan/hooks/",
			"plugins/claude-leviathan/commands/",
			"plugins/claude-leviathan/agents/",
			"plugins/claude-leviathan/skills/checks/",
		} {
			if strings.HasPrefix(low, pre) {
				return true
			}
		}
	}
	return false
}

// ownerPinnedDirs hold the files an official run executes. Every
// tracked file under them must be in the owner's pin list.
var ownerPinnedDirs = []string{
	"scripts/", ".githooks/", ".github/workflows/", ".github/actions/",
}

// rustToolFiles are the Rust tool configs and build scripts an
// official run reads or runs, by file name, at any depth: the
// toolchain pin, clippy, rustfmt, cargo-deny (with its exceptions
// file), and cargo-audit configs, and every build.rs, which runs
// before its crate compiles.
var rustToolFiles = map[string]bool{
	"rust-toolchain": true, "rust-toolchain.toml": true,
	"clippy.toml": true, ".clippy.toml": true,
	"rustfmt.toml": true, ".rustfmt.toml": true,
	"deny.toml": true, ".deny.toml": true, "deny.exceptions.toml": true,
	".deny.exceptions.toml": true, "audit.toml": true, "build.rs": true,
}

// cargoDirFiles are the files Cargo reads from a .cargo folder at any
// depth: config, config.toml, and audit.toml.
var cargoDirFiles = map[string]bool{
	"config": true, "config.toml": true, "audit.toml": true,
}

// isOwnerPinned reports a file the owner must approve by hash: any
// file under ownerPinnedDirs, any .sh or .bash file, any Rust tool
// config or build.rs (rustToolFiles), and any file in a .cargo folder
// that Cargo reads (cargoDirFiles), at any depth. Case is ignored, so
// Scripts/x and Build.rs cannot slip past on Windows.
func isOwnerPinned(p string) bool {
	low := strings.ToLower(p)
	for _, dir := range ownerPinnedDirs {
		if strings.HasPrefix(low, dir) {
			return true
		}
	}
	base := path.Base(low)
	if rustToolFiles[base] ||
		(cargoDirFiles[base] && path.Base(path.Dir(low)) == ".cargo") {
		return true
	}
	ext := extOf(p)
	return ext == "sh" || ext == "bash"
}

// needsOwnerPin reports a tracked file the owner must approve by hash:
// an isOwnerPinned path, or any file with executable mode 100755,
// whatever its name, because a pinned script or a tool can run it.
func needsOwnerPin(p, mode string) bool {
	return mode == "100755" || isOwnerPinned(p)
}

// CheckWorkflows enforces the CI hardening rules.
func CheckWorkflows(root string, idx *Index, r *Report) {
	paths := make([]string, 0, len(idx.SHAs))
	for p := range idx.SHAs {
		if strings.HasPrefix(p, ".github/workflows/") &&
			(strings.HasSuffix(p, ".yml") ||
				strings.HasSuffix(p, ".yaml")) {
			paths = append(paths, p)
		}
	}
	if len(paths) == 0 {
		return
	}
	bodies, err := readBlobs(root, idx, paths)
	if err != nil {
		r.Fail(".github/workflows", 0, "cannot read the workflows",
			"fix the Git tree")
		return
	}
	for _, p := range paths {
		if !workflowOK(string(bodies[p])) {
			r.Fail(p, 0, "workflow is not pinned or least-privilege",
				"fix the workflow")
			return
		}
	}
}
