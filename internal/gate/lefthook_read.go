// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"path"
	"path/filepath"
	"strings"
)

// lhKey is one read line of lefthook.yml: its 1-based line, its key
// path from the root, and its value. An item line ("- meta") adds the
// key "-" with the item as its value.
type lhKey struct {
	line  int
	path  []string
	value string
}

// readLefthook reads the strict subset line by line, without
// recursion. It returns the keys, or the 1-based number of the first
// line it cannot read: a bad form, an odd indent, a jump of more than
// one level, a child under a line with a value, or a repeated key.
func readLefthook(lines []string) ([]lhKey, int) {
	keys := make([]lhKey, 0, len(lines))
	stack := make([]string, 0, 8)
	open := true
	seen := map[string]bool{}
	for n, line := range lines {
		if isLefthookComment(line) {
			continue
		}
		depth, key, value, ok := splitLefthookLine(line)
		if !ok || depth > len(stack) ||
			(depth == len(stack) && !open) {
			return nil, n + 1
		}
		stack = append(stack[:depth], key)
		full := strings.Join(stack, "/")
		if key == "-" {
			full += "=" + value
		}
		if seen[full] {
			return nil, n + 1
		}
		seen[full] = true
		open = key != "-" && value == ""
		path := append([]string(nil), stack...)
		keys = append(keys, lhKey{line: n + 1, path: path, value: value})
	}
	return keys, 0
}

// splitLefthookLine reads one "key:", "key: value", or "- item" line.
// It returns the depth (indent / 2), the key ("-" for an item), the
// value, and whether the line is in the strict subset.
func splitLefthookLine(line string) (int, string, string, bool) {
	if m := lefthookItemLine.FindStringSubmatch(line); m != nil {
		if len(m[1])%2 != 0 {
			return 0, "", "", false
		}
		return len(m[1]) / 2, "-", m[2], true
	}
	m := lefthookKeyLine.FindStringSubmatch(line)
	if m == nil || len(m[1])%2 != 0 {
		return 0, "", "", false
	}
	if m[3] != "" && !lefthookValue.MatchString(m[3]) {
		return 0, "", "", false
	}
	return len(m[1]) / 2, m[2], strings.TrimPrefix(m[3], " "), true
}

// lefthookNoAuto is the top key that stops Lefthook from rewriting the
// fail-closed hook files that scripts/hooks/install.sh writes. Without
// it, the first run after a lefthook.yml change puts back Lefthook's
// own hook files, which pass silently when the binary is missing
// (E-118, E-120).
const lefthookNoAuto = "no_auto_install"

// lefthookShape checks the read keys: output sections, the four hooks,
// in each hook one command that runs its own script, and
// "no_auto_install: true". It returns the line of the first key that
// is not allowed, line 1 when a hook, its run line, or no_auto_install
// is missing, or 0.
func lefthookShape(keys []lhKey) int {
	runs := map[string]int{}
	cmds := map[string]string{}
	noAuto := false
	for _, k := range keys {
		if !lefthookKeyOK(k, cmds) {
			return k.line
		}
		if len(k.path) == 4 && k.path[3] == "run" {
			runs[k.path[0]]++
		}
		if len(k.path) == 1 && k.path[0] == lefthookNoAuto {
			noAuto = true
		}
	}
	for hook := range lefthookHooks {
		if runs[hook] != 1 {
			return 1
		}
	}
	if !noAuto {
		return 1
	}
	return 0
}

// lefthookKeyOK reports one allowed key. Its parent was already
// allowed, because the walk stops at the first refused key. cmds
// keeps each hook's one command name.
func lefthookKeyOK(k lhKey, cmds map[string]string) bool {
	p := k.path
	switch {
	case len(p) == 1 && p[0] == lefthookNoAuto:
		return k.value == "true"
	case len(p) == 1:
		return k.value == "" &&
			(p[0] == "output" || lefthookHooks[p[0]] != "")
	case p[0] == "output":
		return p[1] == "-" && lefthookOutput[k.value]
	case len(p) == 2:
		return (p[1] == "parallel" && k.value == "false") ||
			(p[1] == "commands" && k.value == "")
	case len(p) == 3:
		if name, ok := cmds[p[0]]; ok && name != p[2] {
			return false
		}
		cmds[p[0]] = p[2]
		return p[2] != "-" && k.value == ""
	case len(p) == 4:
		return lefthookCommandKeyOK(p[0], p[3], k.value)
	}
	return false
}

// lefthookCommandKeyOK reports one allowed key inside a command: run
// with the hook's own script, or use_stdin.
func lefthookCommandKeyOK(hook, key, value string) bool {
	switch key {
	case "run":
		return value == lefthookHooks[hook]
	case "use_stdin":
		return value == "true" || value == "false"
	}
	return false
}

// lefthookDiskDirs are the folders Lefthook reads a config from.
var lefthookDiskDirs = []string{"", ".config"}

// lefthookDiskNames are the config names Lefthook reads, in a fixed
// order so the first finding is stable.
var lefthookDiskNames = []string{
	"lefthook", ".lefthook", "lefthook-local", ".lefthook-local",
}

// lefthookDiskExts are the config file types, in a fixed order.
var lefthookDiskExts = []string{"yml", "yaml", "json", "jsonc", "toml"}

// CheckLefthookDisk refuses a Lefthook local or second config that
// sits in the worktree, tracked or not, ignored or not: Lefthook reads
// it from disk, not from the index. It looks where Lefthook looks, the
// root and .config, by exact name, so it never walks the tree.
func CheckLefthookDisk(root string, r *Report) {
	for _, dir := range []string{".lefthook", ".lefthook-local"} {
		if _, err := os.Lstat(filepath.Join(root, dir)); err == nil {
			r.Fail(dir, 0, lefthookDiskMsg, lefthookExtraFix)
			return
		}
	}
	for _, dir := range lefthookDiskDirs {
		for _, name := range lefthookDiskNames {
			for _, ext := range lefthookDiskExts {
				rel := path.Join(dir, name+"."+ext)
				if rel == lefthookPath {
					continue
				}
				_, err := os.Lstat(filepath.Join(root,
					filepath.FromSlash(rel)))
				if err == nil {
					r.Fail(rel, 0, lefthookDiskMsg, lefthookExtraFix)
					return
				}
			}
		}
	}
}
