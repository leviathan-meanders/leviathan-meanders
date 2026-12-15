// Copyright 2026 The Leviathan Meanders Authors.
// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"strings"
)

// This file holds the name, attribute, and config rules for an
// untrusted candidate (spec 00 §3.2). Every match is case-insensitive,
// because Windows and macOS treat "Lefthook.yml" like "lefthook.yml".
// Example: a fork that adds "Internal/Gate/x.go" still changes the
// gate folder once it is checked out on Windows.

// gatePinnedPrefixes are folders a fork may never change.
var gatePinnedPrefixes = []string{
	"cmd/lm-gate/", "internal/gate/", "scripts/", ".github/",
	".opencode/skills/", "plugins/claude-leviathan/hooks/",
	"plugins/claude-leviathan/skills/checks/",
}

// gatePinnedFiles are root files a fork may never change.
var gatePinnedFiles = map[string]bool{
	"go.mod": true, "go.sum": true, "lefthook.yml": true,
	"agents.md": true, "claude.md": true, "gemini.md": true,
}

// isGatePinned reports whether p is a gate file or under a gate folder.
func isGatePinned(p string) bool {
	low := strings.ToLower(p)
	if gatePinnedFiles[low] {
		return true
	}
	for _, pre := range gatePinnedPrefixes {
		if strings.HasPrefix(low, pre) || low+"/" == pre {
			return true
		}
	}
	return false
}

// agentDirs are folders, at any depth, that agents or tools read as
// configuration.
var agentDirs = map[string]bool{".claude": true, ".vscode": true}

// agentNames are file names, at any depth, that agents or tools read
// as configuration or instructions.
var agentNames = map[string]bool{
	".mcp.json": true, ".envrc": true, ".npmrc": true,
	"rust-toolchain": true, "rust-toolchain.toml": true,
	"lean-toolchain": true, "claude.md": true, "claude.local.md": true,
	"agents.md": true, "gemini.md": true,
}

// isUntrustedConfig reports whether p is an agent or tool config file.
func isUntrustedConfig(p string) bool {
	parts := strings.Split(strings.ToLower(p), "/")
	for i, part := range parts {
		if agentDirs[part] && i < len(parts)-1 {
			return true
		}
		if strings.HasPrefix(part, "lefthook") ||
			strings.HasPrefix(part, ".lefthook") ||
			strings.HasPrefix(part, ".pnpmfile.") {
			return true
		}
	}
	base := parts[len(parts)-1]
	if agentNames[base] {
		return true
	}
	if len(parts) >= 2 && parts[len(parts)-2] == ".cargo" {
		return base == "config" || base == "config.toml"
	}
	return false
}

// uiLockfiles are lockfiles the untrusted path cannot review yet,
// because pnpm is not pinned (owner decision 2026-12-14).
var uiLockfiles = map[string]bool{
	"ui/pnpm-lock.yaml": true, "ui/package-lock.json": true,
	"ui/yarn.lock": true,
}

// isUILockfile reports whether p is a UI lockfile.
func isUILockfile(p string) bool {
	return uiLockfiles[strings.ToLower(p)]
}

// outputDirs are build or cache folders that must never be tracked.
var outputDirs = map[string]bool{
	".cache": true, "target": true, "buck-out": true,
	"node_modules": true,
}

// isOutputPath reports whether any folder in p is a build output.
func isOutputPath(p string) bool {
	parts := strings.Split(strings.ToLower(p), "/")
	for _, part := range parts[:len(parts)-1] {
		if outputDirs[part] {
			return true
		}
	}
	return false
}

// ignorableRunes are invisible characters that some file systems drop
// from names, so ".g\u200cit" can act like ".git".
var ignorableRunes = cat("\u200b\u200c\u200d\u200e\u200f",
	"\u202a\u202b\u202c\u202d\u202e",
	"\u206a\u206b\u206c\u206d\u206e\u206f\ufeff")

// badUntrustedName returns a plain-English reason when one segment of
// p is unsafe on Windows, macOS, or Git, or "" when every segment is
// fine.
func badUntrustedName(p string) string {
	for _, part := range strings.Split(p, "/") {
		if why := badSegment(part); why != "" {
			return why
		}
	}
	return ""
}

// badSegment checks one path segment.
func badSegment(part string) string {
	if part == "" || part == "." || part == ".." {
		return "the path has an empty, \".\", or \"..\" part"
	}
	clean := strings.Map(func(r rune) rune {
		if strings.ContainsRune(ignorableRunes, r) {
			return -1
		}
		return r
	}, part)
	low := strings.ToLower(strings.TrimRight(clean, ". "))
	if low == ".git" || clean != part {
		return "the path names .git or hides invisible characters"
	}
	if strings.ContainsAny(part, ":\\") {
		return "the path has a colon or backslash"
	}
	for _, r := range part {
		if r < 0x20 || r == 0x7f {
			return "the path has a control character"
		}
	}
	if strings.HasSuffix(part, ".") || strings.HasSuffix(part, " ") {
		return "the path ends a part with a dot or space"
	}
	if reservedBase[strings.SplitN(low, ".", 2)[0]] {
		return "the path uses a reserved Windows device name"
	}
	if hasShortName(part) {
		return "the path looks like a Windows 8.3 short name"
	}
	return ""
}

// hasShortName reports whether s holds "~" followed by a digit, like
// "GIT~1", which Windows may treat as another file's short name.
func hasShortName(s string) bool {
	for i := 0; i+1 < len(s); i++ {
		if s[i] == '~' && s[i+1] >= '0' && s[i+1] <= '9' {
			return true
		}
	}
	return false
}

// riskyAttrs are .gitattributes names that run drivers or change what
// Git writes or exports.
var riskyAttrs = map[string]bool{
	"filter": true, "diff": true, "merge": true,
	"working-tree-encoding": true, "export-ignore": true,
	"export-subst": true,
}

// riskyAttribute returns the first risky attribute name in one
// .gitattributes line, or "" when the line is safe. "-diff" and
// "!diff" count as diff too.
func riskyAttribute(line string) string {
	line = strings.TrimSpace(line)
	if line == "" || strings.HasPrefix(line, "#") {
		return ""
	}
	fields := strings.Fields(line)
	for _, f := range fields[1:] {
		name := strings.ToLower(strings.TrimLeft(f, "-!"))
		name = strings.SplitN(name, "=", 2)[0]
		if riskyAttrs[name] {
			return name
		}
	}
	return ""
}

// isAttributesFile reports whether p is a .gitattributes file at any
// depth.
func isAttributesFile(p string) bool {
	parts := strings.Split(strings.ToLower(p), "/")
	return parts[len(parts)-1] == ".gitattributes"
}

// isGitmodules reports whether p is a .gitmodules file at any depth.
func isGitmodules(p string) bool {
	parts := strings.Split(strings.ToLower(p), "/")
	return parts[len(parts)-1] == ".gitmodules"
}

// isHookFile reports whether p is a hook script or the hook config.
func isHookFile(p string) bool {
	low := strings.ToLower(p)
	return low == "lefthook.yml" ||
		strings.HasPrefix(low, "scripts/hooks/")
}
