// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"path"
	"regexp"
	"strings"
)

// This file holds the Lefthook rules (ADR-0005). lefthook.yml at the
// repository root is the one owner of the Git hooks. The gate reads it
// with a small, strict line reader: "key:" and "key: value" lines with
// two-space indents, "- item" lines, and whole-line comments. Any other
// YAML form (tabs, quotes, anchors, flow maps, block text, a second
// document) is refused, so Lefthook never reads a key the gate missed.
//
// Example: "  skip: true" under pre-commit is refused as a bypass;
// "      run: scripts/hooks/pre-commit.sh" under pre-commit passes.

// lefthookPath is the one hook config.
const lefthookPath = "lefthook.yml"

// lefthookHooks names the four hooks and the one script each runs.
var lefthookHooks = map[string]string{
	"pre-commit":  "scripts/hooks/pre-commit.sh",
	"commit-msg":  "scripts/hooks/commit-msg.sh",
	"post-commit": "scripts/hooks/post-commit.sh",
	"pre-push":    "scripts/hooks/pre-push.sh",
}

// lefthookOutput lists the output sections Lefthook can print.
var lefthookOutput = map[string]bool{
	"meta": true, "summary": true, "empty_summary": true,
	"success": true, "failure": true, "execution": true,
	"execution_out": true, "execution_info": true, "skips": true,
}

// lefthookConfigExt are the file types Lefthook reads a config from.
var lefthookConfigExt = map[string]bool{
	"yml": true, "yaml": true, "json": true, "jsonc": true, "toml": true,
}

// lefthookConfigNames are the config base names Lefthook reads, main
// and local, before the file type.
var lefthookConfigNames = map[string]bool{
	"lefthook": true, ".lefthook": true,
	"lefthook-local": true, ".lefthook-local": true,
}

// lefthookSourceDirs are Lefthook's script folders.
var lefthookSourceDirs = map[string]bool{
	".lefthook": true, ".lefthook-local": true,
}

var (
	// lefthookBypassKey finds a skip or only key in any letter case,
	// quoted or not, in a block or a flow map, since Lefthook matches
	// key names without case.
	lefthookBypassKey = regexp.MustCompile(
		`(?i)(^|[^a-z0-9_])(skip|only)["']?\s*:`)
	lefthookKeyLine  = regexp.MustCompile(`^( *)([a-z][a-z0-9_-]*):(.*)$`)
	lefthookItemLine = regexp.MustCompile(`^( *)- ([a-z][a-z0-9_]*)$`)
	lefthookValue    = regexp.MustCompile(`^ [a-z0-9_./-]+$`)
)

// Findings for the hook rules.
var (
	lefthookBypassMsg  = "lefthook skip and only keys are hook bypasses"
	lefthookBypassFix  = "remove the key; every hook runs every time"
	lefthookExtraMsg   = "a lefthook local or second config is a hook bypass"
	lefthookExtraFix   = "remove it; lefthook.yml is the one hook config"
	lefthookRetiredMsg = cat("the .githooks folder is retired; ",
		"lefthook.yml owns the hooks")
	lefthookRetiredFix = "delete .githooks/ (ADR-0005)"
	lefthookReadMsg    = "lefthook.yml uses YAML the gate cannot read"
	lefthookReadFix    = cat("use key: value lines with two-space ",
		"indents, no quotes, and no tabs")
	lefthookShapeMsg = cat(
		"lefthook.yml may only run scripts/hooks/<hook>.sh ",
		"for pre-commit, commit-msg, post-commit, and pre-push")
	lefthookShapeFix  = "restore the approved lefthook.yml"
	lefthookUnreadMsg = "cannot read lefthook.yml"
	lefthookDiskMsg   = cat("a lefthook local or second config sits ",
		"in the worktree")
)

// CheckHooks applies the ADR-0005 hook rules to the staged tree: the
// retired .githooks folder, a second or local Lefthook config at any
// depth and in any letter case, and the content of lefthook.yml.
func CheckHooks(root string, idx *Index, r *Report) {
	for p := range idx.Paths {
		if msg, fix := hookPathFinding(p); msg != "" {
			r.Fail(p, 0, msg, fix)
			return
		}
	}
	if idx.SHAs[lefthookPath] == "" {
		return // CheckRequired reports the missing file.
	}
	body, err := blobAt(root, idx, lefthookPath)
	if err != nil {
		r.Fail(lefthookPath, 0, lefthookUnreadMsg, "fix the Git tree")
		return
	}
	if line, msg, fix := lefthookFinding(string(body)); msg != "" {
		r.Fail(lefthookPath, line, msg, fix)
	}
}

// hookPathFinding returns the finding for one tracked path, or two
// empty strings.
func hookPathFinding(p string) (string, string) {
	if strings.HasPrefix(strings.ToLower(p), ".githooks/") {
		return lefthookRetiredMsg, lefthookRetiredFix
	}
	if isLefthookExtra(p) {
		return lefthookExtraMsg, lefthookExtraFix
	}
	return "", ""
}

// isLefthookExtra reports a Lefthook config other than the root
// lefthook.yml, or a file in a Lefthook script folder. Example:
// docs/LEFTHOOK-LOCAL.yml, .config/lefthook.toml, and
// .lefthook/pre-commit/x.sh are extras; lefthook.yml is not.
func isLefthookExtra(p string) bool {
	if p == lefthookPath {
		return false
	}
	low := strings.ToLower(p)
	parts := strings.Split(low, "/")
	for _, dir := range parts[:len(parts)-1] {
		if lefthookSourceDirs[dir] {
			return true
		}
	}
	base := parts[len(parts)-1]
	ext := path.Ext(base)
	name := strings.TrimSuffix(base, ext)
	return lefthookConfigExt[strings.TrimPrefix(ext, ".")] &&
		lefthookConfigNames[name]
}

// lefthookFinding checks lefthook.yml. It returns the 1-based line and
// the finding, or 0 and two empty strings.
func lefthookFinding(src string) (int, string, string) {
	lines := strings.Split(src, "\n")
	for n, line := range lines {
		if isLefthookComment(line) {
			continue
		}
		if lefthookBypassKey.MatchString(line) {
			return n + 1, lefthookBypassMsg, lefthookBypassFix
		}
	}
	keys, bad := readLefthook(lines)
	if bad > 0 {
		return bad, lefthookReadMsg, lefthookReadFix
	}
	if line := lefthookShape(keys); line > 0 {
		return line, lefthookShapeMsg, lefthookShapeFix
	}
	return 0, "", ""
}

// isLefthookComment reports a blank line or a whole-line comment.
func isLefthookComment(line string) bool {
	t := strings.TrimLeft(line, " ")
	return t == "" || strings.HasPrefix(t, "#")
}
