// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// CheckToolPaths refuses git or gh from inside the worktree or vault,
// or from a relative path, so a planted binary there cannot skip a
// gate step.
func CheckToolPaths(root string) error {
	for _, name := range []string{"git", "gh"} {
		p, err := exec.LookPath(name)
		if err != nil {
			if name == "gh" {
				continue
			}
			return fmt.Errorf("%s is missing", name)
		}
		if !filepath.IsAbs(p) {
			return fmt.Errorf("%s path is relative", name)
		}
		if insideTool(root, p) {
			return fmt.Errorf("%s is inside the worktree or vault",
				name)
		}
	}
	return nil
}

// CheckEnclosingTools guards start and every ancestor directory that
// holds a .git entry before git rev-parse runs, checking both the
// lexical and link-resolved paths so a linked subdirectory cannot
// bypass the root or vault check.
func CheckEnclosingTools(start string) error {
	abs, err := filepath.Abs(start)
	if err != nil {
		return err
	}
	real, err := resolvePath(start)
	if err != nil {
		return err
	}
	if err := checkAncestors(abs); err != nil {
		return err
	}
	if real != abs {
		return checkAncestors(real)
	}
	return nil
}

func checkAncestors(dir string) error {
	if err := CheckToolPaths(dir); err != nil {
		return err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			if err := CheckToolPaths(dir); err != nil {
				return err
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return nil
		}
		dir = parent
	}
}

// insideTool reports a tool path inside the worktree or the vault.
// It resolves symlinks, Windows junctions, 8.3 short names, and
// device prefixes top-down, failing closed on any error.
func insideTool(root, path string) bool {
	absRoot, err := resolvePath(root)
	if err != nil {
		return true
	}
	absPath, err := resolvePath(path)
	if err != nil {
		return true
	}
	vault, err := resolvePath(filepath.Join(absRoot, "..",
		"leviathan-meanders-vault"))
	if err != nil {
		return true
	}
	for _, base := range []string{absRoot, vault} {
		b, p := base, absPath
		if runtime.GOOS == "windows" {
			b = strings.ToLower(b)
			p = strings.ToLower(p)
		}
		rel, err := filepath.Rel(b, p)
		if err != nil {
			continue
		}
		if rel != ".." &&
			!strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return true
		}
	}
	return false
}

// stripDevicePrefix normalizes Windows \\?\X:\, \\.\X:\, and \??\X:\
// prefixes to X:\ and refuses other device, NT, or UNC prefixes.
func stripDevicePrefix(p string) (string, error) {
	if len(p) < 4 {
		return p, nil
	}
	pre := strings.ReplaceAll(p[:4], "/", `\`)
	if pre != `\\?\` && pre != `\\.\` && pre != `\??\` {
		return p, nil
	}
	rest := p[4:]
	if isDriveAbs(rest) {
		return rest, nil
	}
	return "", fmt.Errorf("device path %q is not allowed", p)
}

func isASCIIAlpha(b byte) bool {
	return (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z')
}

func isWinSlash(b byte) bool {
	return b == '\\' || b == '/'
}

func hasDrivePrefix(p string) bool {
	return len(p) >= 2 && isASCIIAlpha(p[0]) && p[1] == ':'
}

func isDriveAbs(p string) bool {
	return len(p) >= 3 && hasDrivePrefix(p) && isWinSlash(p[2])
}

// anchorPath resolves absolute, drive-rooted, and relative prefixes
// against cur, failing closed on Windows drive-relative or UNC paths.
func anchorPath(p, cur, sep string, win bool) (string, string, bool,
	error) {
	if !win {
		if len(p) > 0 && p[0] == '/' {
			return "/", p[1:], true, nil
		}
		return cur, p, false, nil
	}
	if isDriveAbs(p) {
		return p[:2] + sep, p[3:], true, nil
	}
	if hasDrivePrefix(p) {
		return "", "", false,
			fmt.Errorf("drive-relative path %q is not allowed", p)
	}
	if len(p) > 0 && isWinSlash(p[0]) {
		if len(p) >= 2 && isWinSlash(p[1]) {
			return "", "", false,
				fmt.Errorf("UNC path %q is not allowed", p)
		}
		if !hasDrivePrefix(cur) {
			return "", "", false,
				fmt.Errorf("cannot anchor rooted path %q", p)
		}
		return cur[:2] + sep, p[1:], true, nil
	}
	return cur, p, false, nil
}

// splitPathParts splits a path body into raw components without
// collapsing ".." across unresolved symlinks or junctions.
func splitPathParts(s string, win bool) []string {
	return strings.FieldsFunc(s, func(r rune) bool {
		return r == '/' || (win && r == '\\')
	})
}

// resolvePath expands symlinks and Windows junctions top-down (one
// component at a time) so ".." never cancels an unresolved link, then
// runs EvalSymlinks to expand Windows 8.3 short names. A chain over
// 16 links fails closed.
func resolvePath(p string) (string, error) {
	clean, err := stripDevicePrefix(p)
	if err != nil {
		return "", err
	}
	win := runtime.GOOS == "windows"
	sep := string(filepath.Separator)
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	cur, rest, anchored, err := anchorPath(clean, wd, sep, win)
	if err != nil {
		return "", err
	}
	queue := splitPathParts(rest, win)
	if !anchored {
		baseCur, wdRest, _, err := anchorPath(wd, wd, sep, win)
		if err != nil {
			return "", err
		}
		cur = baseCur
		queue = append(splitPathParts(wdRest, win), queue...)
	}
	return walkLinks(p, cur, queue, sep, win)
}

func walkLinks(p, cur string, queue []string, sep string,
	win bool) (string, error) {
	hops := 0
	for len(queue) > 0 {
		part := queue[0]
		queue = queue[1:]
		if part == "." {
			continue
		}
		if part == ".." {
			cur = filepath.Dir(cur)
			continue
		}
		next := filepath.Join(cur, part)
		target, err := os.Readlink(next)
		if err != nil {
			cur = next
			continue
		}
		hops++
		if hops > 16 {
			return "", fmt.Errorf("too many links in %q", p)
		}
		target, err = stripDevicePrefix(target)
		if err != nil {
			return "", err
		}
		nextCur, tRest, _, err := anchorPath(target, cur, sep, win)
		if err != nil {
			return "", err
		}
		cur = nextCur
		queue = append(splitPathParts(tRest, win), queue...)
	}
	cur = evalExistingPrefix(cur, filepath.EvalSymlinks)
	return stripDevicePrefix(cur)
}

// evalExistingPrefix expands Windows 8.3 short names on the longest
// existing ancestor of cur so missing leaf paths match resolved roots.
func evalExistingPrefix(cur string,
	eval func(string) (string, error)) string {
	probe := cur
	var tail []string
	for {
		if real, err := eval(probe); err == nil {
			for i := len(tail) - 1; i >= 0; i-- {
				real = filepath.Join(real, tail[i])
			}
			return real
		}
		parent := filepath.Dir(probe)
		if parent == probe {
			return cur
		}
		tail = append(tail, filepath.Base(probe))
		probe = parent
	}
}
