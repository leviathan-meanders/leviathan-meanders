// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// CheckName applies the file-name allowlist and banlist.
func CheckName(e Entry, r *Report) {
	if e.Deleted {
		return
	}
	p := e.Path
	if p == ".cache" || strings.HasPrefix(p, ".cache/") {
		r.Fail(p, 0, "the cache folder is not tracked",
			"remove it from Git")
		return
	}
	if p == ".devcontainer" ||
		strings.HasPrefix(p, ".devcontainer/") {
		r.Fail(p, 0, "container config is banned",
			"remove the devcontainer")
		return
	}
	if badPath(p) {
		r.Fail(p, 0, "path is not safe on Windows and Linux",
			"rename every path part")
		return
	}
	if strings.HasSuffix(p, ".env.example") {
		return
	}
	b := baseOf(p)
	ext := extOf(p)
	if bannedExt[ext] {
		r.Fail(p, 0, "file type is banned", "remove the file")
		return
	}
	if bannedBase[b] {
		r.Fail(p, 0, "file name is banned", "rename the file")
		return
	}
	if allowedBase[b] {
		return
	}
	low := strings.ToLower(b)
	if low == "dockerfile" || low == "containerfile" ||
		strings.HasPrefix(low, "docker-compose.") ||
		strings.HasPrefix(low, "compose.") ||
		strings.HasPrefix(low, "dockerfile.") ||
		strings.HasPrefix(low, "containerfile.") {
		r.Fail(p, 0, "container file is banned", "remove the file")
		return
	}
	if ext == "" {
		r.Fail(p, 0, "unknown file type", "add an extension")
		return
	}
	if !allowedExt[ext] {
		r.Fail(p, 0, "file type is not allowlisted", "remove it")
	}
}

func badPath(p string) bool {
	if len(p) > 240 {
		return true
	}
	if strings.Contains(p, "\\") {
		return true
	}
	for _, part := range strings.Split(p, "/") {
		if part == "" || badComponent(part) {
			return true
		}
	}
	return false
}

func badComponent(part string) bool {
	if strings.HasSuffix(part, ".") || strings.HasSuffix(part, " ") {
		return true
	}
	low := strings.ToLower(part)
	if reservedBase[strings.SplitN(low, ".", 2)[0]] {
		return true
	}
	for _, r := range part {
		if r < 0x20 || r == 0x7f {
			return true
		}
		if strings.ContainsRune(`<>:"|?*`, r) {
			return true
		}
	}
	return false
}

// CheckMode rejects symlinks, submodules, and type changes.
func CheckMode(e Entry, r *Report) {
	if e.Deleted {
		return
	}
	if e.NewMode == "120000" || e.NewMode == "160000" {
		r.Fail(e.Path, 0, "symlinks and submodules are banned",
			"replace it with a regular file")
		return
	}
	if e.TypeChanged {
		r.Fail(e.Path, 0, "file type change is banned",
			"delete and re-add it")
		return
	}
	if strings.HasPrefix(e.Path, "scripts/") &&
		strings.HasSuffix(e.Path, ".sh") {
		if e.NewMode != "100755" {
			r.Fail(e.Path, 0, "script must be executable",
				"git update-index --chmod=+x")
		}
	}
}

// CheckPHP keeps PHP inside the two plugins.
func CheckPHP(e Entry, r *Report) {
	if e.Deleted || extOf(e.Path) != "php" {
		return
	}
	if strings.HasPrefix(e.Path, "wp-plugin/") ||
		strings.HasPrefix(e.Path, "xenforo-addon/") {
		return
	}
	r.Fail(e.Path, 0, "PHP is only allowed in the two plugins",
		"move it under wp-plugin/ or xenforo-addon/")
}

// cudaExt lists C and C++ file types. The C header for the Go to Rust
// ABI waits on spec 01: it is either generated outside Git or allowed
// under engine_rust/include/ when spec 01 picks the C ABI.
var cudaExt = map[string]bool{
	"cpp": true, "cc": true, "cxx": true, "h": true, "hpp": true,
	"cu": true, "cuh": true,
}

// CheckLangFolders keeps Rust in engine_rust/ and C++ in
// engine_cuda/ (ADR-0001). C++ is for CUDA only.
func CheckLangFolders(e Entry, r *Report) {
	if e.Deleted {
		return
	}
	ext := extOf(e.Path)
	if ext == "rs" && !strings.HasPrefix(e.Path, "engine_rust/") {
		r.Fail(e.Path, 0, "Rust is only allowed in engine_rust/",
			"move it under engine_rust/")
	}
	if cudaExt[ext] && !strings.HasPrefix(e.Path, "engine_cuda/") {
		r.Fail(e.Path, 0, "C++ is only allowed in engine_cuda/",
			"move CUDA code under engine_cuda/; CPU code is Rust")
	}
}

// CheckSize rejects files over their type limit.
func CheckSize(e Entry, r *Report) {
	if e.Deleted {
		return
	}
	limit := sizeLimit(e.Path)
	if e.Size > limit {
		r.Fail(e.Path, 0,
			fmt.Sprintf("file is %d bytes; limit is %d",
				e.Size, limit), "split or remove the file")
	}
}

// CheckModes validates every index entry.
func CheckModes(idx *Index, r *Report) {
	for p, m := range idx.Modes {
		if m == "120000" || m == "160000" {
			r.Fail(p, 0, "symlinks and submodules are banned",
				"replace it with a regular file")
			continue
		}
		if strings.HasPrefix(p, "scripts/") &&
			strings.HasSuffix(p, ".sh") {
			if m != "100755" {
				r.Fail(p, 0,
					"script must be executable in the index",
					"git update-index --chmod=+x "+p)
			}
		}
	}
}

// CheckLicenseFile requires the Apache-2.0 license text.
func CheckLicenseFile(idx *Index, root string, r *Report) {
	var body []byte
	found := false
	for i := range idx.Entries {
		e := &idx.Entries[i]
		if e.Path != "LICENSE" {
			continue
		}
		found = true
		if e.Deleted {
			r.Fail("LICENSE", 0, "LICENSE is deleted",
				"restore the Apache-2.0 license")
			return
		}
		body = e.Content
	}
	if !found {
		if idx.SHAs["LICENSE"] != "" {
			data, err := blobAt(root, idx, "LICENSE")
			if err != nil {
				r.Fail("LICENSE", 0,
					"cannot read the staged LICENSE",
					"restore the Apache-2.0 license")
				return
			}
			body = data
		} else {
			data, err := os.ReadFile(
				filepath.Join(root, "LICENSE"))
			if err != nil {
				r.Fail("LICENSE", 0,
					"LICENSE is missing or unreadable",
					"restore the Apache-2.0 license")
				return
			}
			body = data
		}
	}
	text := string(body)
	ok := strings.Contains(text,
		"http://www.apache.org/licenses/LICENSE-2.0") ||
		(strings.Contains(text, "Apache License") &&
			strings.Contains(text, "Version 2.0"))
	if !ok {
		r.Fail("LICENSE", 0, "LICENSE is not Apache-2.0",
			"restore the Apache-2.0 license text")
	}
}

// requiredFiles are the files the gate cannot run without.
var requiredFiles = []string{
	"LICENSE", ".gitattributes", "lefthook.yml",
	"scripts/hooks/pre-commit.sh", "scripts/hooks/commit-msg.sh",
	"scripts/hooks/post-commit.sh", "scripts/hooks/pre-push.sh",
	"scripts/hooks/install.sh", "scripts/hooks/stubs.sh",
	"scripts/gate.sh", "specs/00-gates.md", "go.mod",
	"cmd/lm-gate/main.go", "AGENTS.md", "CLAUDE.md", "GEMINI.md",
	"internal/gate/checks.go", "internal/gate/functions.go",
	"internal/gate/index.go", "internal/gate/matcher.go",
	"internal/gate/names.go", "internal/gate/policy.go",
	"internal/gate/push.go", "internal/gate/receipt.go",
	"internal/gate/report.go", "internal/gate/root.go", "internal/gate/secrets.go",
	"internal/gate/spec.go", "internal/gate/text.go",
	"internal/gate/tree.go", "internal/gate/workflows.go",
	"internal/gate/keyacl_other.go", "internal/gate/keyacl_windows.go",
	"internal/gate/format.go", "internal/gate/workflow_rules.go",
	"internal/gate/cache.go", "internal/gate/lefthook.go",
	"internal/gate/lefthook_read.go", "internal/gate/hookspath.go",
}

// CheckRequired confirms the gate's own files survive.
func CheckRequired(idx *Index, r *Report) {
	for _, p := range requiredFiles {
		if !idx.Paths[p] {
			r.Fail(p, 0, "required file is missing", "restore it")
		}
	}
}

// isGatePath reports a path inside the gate source.
func isGatePath(p string) bool {
	return strings.HasPrefix(p, "cmd/lm-gate/") ||
		strings.HasPrefix(p, "internal/gate/")
}

// CheckCaseDuplicates rejects paths that collide by case.
func CheckCaseDuplicates(idx *Index, r *Report) {
	names := map[string]string{}
	add := func(orig string) bool {
		low := strings.ToLower(orig)
		if other, ok := names[low]; ok && other != orig {
			return false
		}
		names[low] = orig
		return true
	}
	for p := range idx.Paths {
		if !add(p) {
			r.Fail(p, 0, "path collides by case",
				"rename one of them")
			continue
		}
		parts := strings.Split(p, "/")
		for i := 1; i < len(parts); i++ {
			if !add(strings.Join(parts[:i], "/")) {
				r.Fail(p, 0, "folder collides by case",
					"rename one of them")
				break
			}
		}
	}
}
