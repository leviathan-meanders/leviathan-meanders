// SPDX-License-Identifier: Apache-2.0
package coord

import (
	"fmt"
	"strings"
)

// CleanPath checks one claimed repository path and returns it
// unchanged. A path is relative, uses "/" only, and has no ".",
// "..", or empty segment. A single trailing "/" marks a folder.
func CleanPath(p string) (string, error) {
	if p == "" {
		return "", fmt.Errorf("path is empty; fix: name a repository " +
			"file, or a folder ending in /")
	}
	if len(p) > MaxPathLen {
		return "", fmt.Errorf("path is longer than %d bytes; fix: "+
			"claim a shorter path or its folder", MaxPathLen)
	}
	if err := pathShape(p); err != nil {
		return "", err
	}
	body := strings.TrimSuffix(p, "/")
	for _, seg := range strings.Split(body, "/") {
		if err := segmentOK(p, seg); err != nil {
			return "", err
		}
	}
	return p, nil
}

// segmentOK refuses one path segment that is empty, "." or "..",
// that Windows would silently rename (a trailing "." or " "), that
// looks like an 8.3 short name ("~" then a digit), or that is a
// Windows reserved device name. Each of these could make two
// different claims name the same file on disk.
func segmentOK(p, seg string) error {
	if seg == "" || seg == "." || seg == ".." {
		return fmt.Errorf("path %q has an empty, \".\" or "+
			"\"..\" segment; fix: use a plain relative path", p)
	}
	if strings.HasSuffix(seg, ".") || strings.HasSuffix(seg, " ") {
		return fmt.Errorf("path %q has a segment ending in \".\" "+
			"or a space, which Windows drops; fix: remove it", p)
	}
	if hasShortName(seg) {
		return fmt.Errorf("path %q has \"~\" before a digit, like a "+
			"Windows 8.3 short name; fix: use the full long name", p)
	}
	if isDeviceName(seg) {
		return fmt.Errorf("path %q names a Windows reserved device "+
			"(such as CON or NUL); fix: rename that segment", p)
	}
	return nil
}

// hasShortName reports whether seg holds "~" followed by a digit.
func hasShortName(seg string) bool {
	for i := 0; i+1 < len(seg); i++ {
		if seg[i] == '~' && seg[i+1] >= '0' && seg[i+1] <= '9' {
			return true
		}
	}
	return false
}

// isDeviceName reports whether seg, before its first ".", is a
// Windows reserved device name, ignoring case: CON, PRN, AUX, NUL,
// COM1 to COM9, or LPT1 to LPT9.
func isDeviceName(seg string) bool {
	base := strings.ToUpper(seg)
	if i := strings.IndexByte(base, '.'); i >= 0 {
		base = base[:i]
	}
	switch base {
	case "CON", "PRN", "AUX", "NUL":
		return true
	}
	if len(base) != 4 || base[3] < '1' || base[3] > '9' {
		return false
	}
	return base[:3] == "COM" || base[:3] == "LPT"
}

// pathShape refuses absolute paths, backslashes, drive letters, and
// control bytes.
func pathShape(p string) error {
	if strings.HasPrefix(p, "/") {
		return fmt.Errorf("path %q is absolute; fix: use a path "+
			"relative to the repository root", p)
	}
	if strings.Contains(p, "\\") {
		return fmt.Errorf("path %q holds a backslash; fix: use / "+
			"between folders", p)
	}
	if len(p) > 1 && p[1] == ':' {
		return fmt.Errorf("path %q starts with a drive letter; fix: "+
			"use a path relative to the repository root", p)
	}
	for i := 0; i < len(p); i++ {
		if p[i] < 0x20 || p[i] == 0x7f {
			return fmt.Errorf("path %q holds a control byte; fix: "+
				"remove it", p)
		}
	}
	return nil
}

// Overlaps reports whether two claimed paths touch the same files.
// It ignores case, because Windows does. Two paths overlap when they
// are equal, or when one is a folder (ends in "/") that holds the
// other.
func Overlaps(a, b string) bool {
	la, lb := strings.ToLower(a), strings.ToLower(b)
	if la == lb {
		return true
	}
	if strings.HasSuffix(la, "/") && strings.HasPrefix(lb, la) {
		return true
	}
	return strings.HasSuffix(lb, "/") && strings.HasPrefix(la, lb)
}

// IsProtected reports whether p overlaps a path in Protected.
func IsProtected(p string) bool {
	for _, x := range Protected {
		if Overlaps(p, x) {
			return true
		}
	}
	return false
}
