// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
)

type secretPattern struct {
	re  *regexp.Regexp
	lit string
}

var secretPatterns = []secretPattern{
	{regexp.MustCompile(`(?i)begin [a-z0-9 ]*private key`),
		"private key"},
	{regexp.MustCompile(cat(`(?i)AK`, "IA",
		`[0-9A-Z]{16}`)), "akia"},
	{regexp.MustCompile(cat(`(?i)(?:`, "ASIA|ABIA|ACCA|AGPA|",
		"AIDA|AIPA|ANPA|ANVA|APKA|AROA|ASCA", `)`,
		`[0-9A-Z]{16}`)), ""},
	{regexp.MustCompile(cat(`(?i)(aws_)?secret_?access_?key`,
		`["']?\s*[:=]`)), "secret"},
	{regexp.MustCompile(`(?i)access_?key_?id["']?\s*[:=]`),
		"access"},
	{regexp.MustCompile(`(?i)gh[pousr]_[A-Za-z0-9]{36,}`),
		"gh"},
	{regexp.MustCompile(cat(`(?i)github`, "_pat_",
		`[A-Za-z0-9_]{20,}`)), "github_pat_"},
	{regexp.MustCompile(cat(`(?i)gl`, "pat-",
		`[A-Za-z0-9_-]{20,}`)), "glpat-"},
	{regexp.MustCompile(`(?i)xox[baprs]-`), "xox"},
	{regexp.MustCompile(`(?i)sk_live_[A-Za-z0-9]{20,}`),
		"sk_live_"},
	{regexp.MustCompile(`(?i)sk_test_[A-Za-z0-9]{20,}`),
		"sk_test_"},
	{regexp.MustCompile(`(?i)rk_live_[A-Za-z0-9]{20,}`),
		"rk_live_"},
	{regexp.MustCompile(`(?i)rk_test_[A-Za-z0-9]{20,}`),
		"rk_test_"},
	{regexp.MustCompile(cat(`(?i)sk-(ant-|proj-)`,
		`[A-Za-z0-9_-]{20,}`)), "sk-"},
	{regexp.MustCompile(cat(`(?i)sk-svcacct-`,
		`[A-Za-z0-9_-]{20,}`)), "sk-svcacct-"},
	{regexp.MustCompile(`(?i)npm_[A-Za-z0-9]{36}`), "npm_"},
	{regexp.MustCompile(cat(`(?i)["']?password["']?\s*[:=]\s*`,
		`["']?[^\s"']{6,}`)), "password"},
	{regexp.MustCompile(cat(`(?i)["']?password["']?\s*[:=]\s*`,
		`["'][^"']{6,}["']`)), "password"},
	{regexp.MustCompile(cat(`(?i)["']?passwd["']?\s*[:=]\s*`,
		`["']?[^\s"']{6,}`)), "passwd"},
	{regexp.MustCompile(cat(`(?i)["']?passwd["']?\s*[:=]\s*`,
		`["'][^"']{6,}["']`)), "passwd"},
	{regexp.MustCompile(cat(`(?i)["']?pwd["']?\s*[:=]\s*`,
		`["']?[^\s"']{6,}`)), "pwd"},
	{regexp.MustCompile(cat(`(?i)["']?pwd["']?\s*[:=]\s*`,
		`["'][^"']{6,}["']`)), "pwd"},
	{regexp.MustCompile(`(?i)\bsk-[A-Za-z0-9]{20,}`), "sk-"},
	{regexp.MustCompile(cat(`(?i)AI`, "za",
		`[0-9A-Za-z_-]{35}`)), "aiza"},
	{regexp.MustCompile(cat(`(?i)ey`, "J",
		`[A-Za-z0-9_-]{10,}\.`)), "eyj"},
}

var homePattern = regexp.MustCompile(
	cat(`(?i)(^|[^A-Za-z0-9._-])(`,
		`[A-Z]:[\\/]{1,2}Users[\\/]{1,2}[^/\s\\]+`,
		`|/`, "home/", `[^/\s]+`,
		`|/`, "Users/", `[^/\s]+`,
		`|/`, "root/", `[^/\s]+`,
		`|/mnt/[a-z]/`, "Users/", `[^/\s]+`,
		`|%USER`, "PROFILE%)"))

var uncPattern = regexp.MustCompile(
	cat(`(?i)([\\/]{2}[^/\s\\]+[\\/]Users[\\/][^/\s\\]+`,
		`|\\Users\\[^/\s\\]+)`))

func homeMatch(s string) bool {
	return homePattern.MatchString(s) || uncPattern.MatchString(s)
}

func homeIndex(b []byte) []int {
	if at := homePattern.FindIndex(b); at != nil {
		return at
	}
	return uncPattern.FindIndex(b)
}

// CheckSecrets scans paths and raw bytes for tokens and machine paths.
func CheckSecrets(e Entry, r *Report) {
	lowerPath := strings.ToLower(e.Path)
	if homeMatch(e.Path) {
		r.Fail("{PATH}", 0, "machine user path",
			"use a placeholder")
		return
	}
	for _, p := range secretPatterns {
		if p.lit != "" && !strings.Contains(lowerPath, p.lit) {
			continue
		}
		if p.re.MatchString(e.Path) {
			r.Fail("{PATH}", 0, "possible secret in a path",
				"rename the file")
			return
		}
	}
	if len(e.Content) == 0 {
		return
	}
	lower := bytes.ToLower(e.Content)
	for _, p := range secretPatterns {
		if p.lit != "" && !bytes.Contains(lower, []byte(p.lit)) {
			continue
		}
		if at := p.re.FindIndex(e.Content); at != nil {
			r.Fail(e.Path, lineAt(e.Content, at[0]),
				"possible secret", "remove it and rotate it")
			return
		}
	}
	if !homePrefilter(lower) {
		return
	}
	if at := homeIndex(e.Content); at != nil {
		r.Fail(e.Path, lineAt(e.Content, at[0]),
			"machine user path", "use a placeholder")
	}
}

func homePrefilter(lower []byte) bool {
	lits := [][]byte{
		[]byte(cat("/", "home/")), []byte(cat("/", "users/")),
		[]byte(cat("/", "root/")), []byte("/mnt/"),
		[]byte("\\users"), []byte(":/users"), []byte(":\\users"),
		[]byte("//users"), []byte("/users\\"),
		[]byte(cat("%user", "profile%")),
	}
	for _, lit := range lits {
		if bytes.Contains(lower, lit) {
			return true
		}
	}
	return false
}

func sensitivePath(p string) bool {
	if homeMatch(p) {
		return true
	}
	for _, sp := range secretPatterns {
		if sp.re.MatchString(p) {
			return true
		}
	}
	return false
}

func secretText(s string) bool {
	for _, sp := range secretPatterns {
		if sp.re.MatchString(s) {
			return true
		}
	}
	return homeMatch(s)
}

// ScanText rejects secrets and private names in text sent to GitHub.
func ScanText(root, text string) error {
	m, err := loadDeny(root)
	if err != nil {
		return err
	}
	if m.match(text) {
		return fmt.Errorf("the text matches the private deny-list")
	}
	if secretText(text) {
		return fmt.Errorf("the text contains a possible secret")
	}
	return nil
}
