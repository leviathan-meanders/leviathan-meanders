// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"bytes"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"unicode/utf8"
)

var bomUTF8 = []byte{0xEF, 0xBB, 0xBF}

// vaultOverrides and vaultDefault are set only by tests. Production
// code never reads the environment for the vault path.
var (
	vaultOverrides sync.Map
	vaultDefaultMu sync.RWMutex
	vaultDefault   string
)

// CheckEncoding validates UTF-8, BOM, NUL bytes, and line endings.
func CheckEncoding(e Entry, r *Report) {
	if bytes.IndexByte(e.Content, 0) >= 0 {
		r.Fail(e.Path, 1, "binary content in a text file",
			"save it as UTF-8 text")
		return
	}
	if !utf8.Valid(e.Content) {
		r.Fail(e.Path, 0, "file is not valid UTF-8",
			"save it as UTF-8")
		return
	}
	if bytes.HasPrefix(e.Content, bomUTF8) {
		r.Fail(e.Path, 1, "UTF-8 byte-order mark is banned",
			"remove the BOM")
	}
	if at := bytes.IndexByte(e.Content, '\r'); at >= 0 {
		r.Fail(e.Path, lineAt(e.Content, at),
			"CRLF line endings are banned", "use LF")
	}
}

// CheckGeometry applies the 400-line and 80-character rules.
func CheckGeometry(e Entry, r *Report) {
	if !IsGeometry(e.Path) {
		return
	}
	lines := splitLines(e.Content)
	if len(lines) > 400 {
		r.Fail(e.Path, 0,
			fmt.Sprintf("%d lines; limit is 400", len(lines)),
			"split the file")
	}
	for n, line := range lines {
		if utf8.RuneCountInString(line) > 80 {
			if isPinnedUses(e.Path, line) {
				continue
			}
			r.Fail(e.Path, n+1,
				"line is longer than 80 characters",
				"wrap the line")
			return
		}
	}
}

func isPinnedUses(p, line string) bool {
	if !strings.HasPrefix(p, ".github/workflows/") {
		return false
	}
	trim := strings.TrimSpace(line)
	if !strings.HasPrefix(trim, "uses:") &&
		!strings.HasPrefix(trim, "- uses:") {
		return false
	}
	at := strings.LastIndex(trim, "@")
	return at >= 0 && isHexSHA(trim[at+1:])
}

// CheckLicense requires a real SPDX header on source files.
func CheckLicense(e Entry, r *Report) {
	if !IsSource(e.Path) {
		return
	}
	head := splitLines(e.Content)
	head = head[:min(len(head), 5)]
	for _, line := range head {
		if isSPDX(line) {
			return
		}
	}
	r.Fail(e.Path, 1, "missing Apache-2.0 SPDX header",
		"add the SPDX line at the top")
}

func isSPDX(line string) bool {
	s := strings.TrimSpace(line)
	s = strings.TrimPrefix(s, "<!--")
	s = strings.TrimSuffix(s, "-->")
	for _, p := range []string{"//", "/*", "*", "#", "--", ";"} {
		s = strings.TrimSpace(strings.TrimPrefix(s, p))
	}
	s = strings.TrimSpace(strings.TrimSuffix(s, "*/"))
	return s == "SPDX-License-Identifier: Apache-2.0"
}

// CheckShebang keeps scripts on Bash.
func CheckShebang(e Entry, r *Report) {
	if !IsShell(e.Path) {
		return
	}
	lines := splitLines(e.Content)
	if len(lines) == 0 || !strings.HasPrefix(lines[0], "#!") {
		r.Fail(e.Path, 1, "script needs a Bash shebang",
			"add #!/usr/bin/env bash")
		return
	}
	fields := strings.Fields(lines[0][2:])
	if len(fields) == 0 {
		r.Fail(e.Path, 1, "script needs a Bash shebang",
			"add #!/usr/bin/env bash")
		return
	}
	interp := fields[0]
	if path.Base(interp) == "env" {
		args := fields[1:]
		if len(args) > 0 && args[0] == "-S" {
			args = args[1:]
		}
		if len(args) < 1 {
			r.Fail(e.Path, 1, "script needs a Bash shebang",
				"add #!/usr/bin/env bash")
			return
		}
		interp = args[0]
	}
	if path.Base(interp) != "bash" {
		r.Fail(e.Path, 1, "script must run under Bash",
			"use #!/usr/bin/env bash")
	}
}

// CheckShell bans the forbidden Windows shell in code and config.
func CheckShell(e Entry, r *Report) {
	if !scanText(e.Path) || IsRuleDoc(e.Path) {
		return
	}
	words := []string{cat("pw", "sh"), cat("power", "shell"), cat(".", "ps1")}
	lower := bytes.ToLower(e.Content)
	for _, w := range words {
		if at := bytes.Index(lower, []byte(w)); at >= 0 {
			r.Fail(e.Path, lineAt(e.Content, at),
				"forbidden Windows shell reference",
				"use Bash instead")
			return
		}
	}
}

func scanText(p string) bool {
	return IsSource(p) || IsConfig(p)
}

var suppressionAny = []*regexp.Regexp{
	regexp.MustCompile(cat(`(?i)//\s*no`, "lint")),
	regexp.MustCompile(cat(`(?i)/\*\s*no`, "lint")),
	// The marker anywhere in a line, with its next-line, begin, and
	// end forms. Raw strings: in a quoted one, \b is a backspace,
	// not a word edge.
	regexp.MustCompile(cat(`(?i)\bNO`, `LINT(NEXTLINE|BEGIN|END)?\b`)),
	// The upper-case marker right after any character, as clang-tidy
	// reads it: a letter glued to its front still makes a marker there,
	// though no word edge comes before it.
	regexp.MustCompile(cat(`NO`, `LINT(NEXTLINE|BEGIN|END)?([^A-Za-z]|$)`)),
	regexp.MustCompile(cat(`(?i)es`, "lint", `-disable`)),
	regexp.MustCompile(cat(`(?i)@ts`, "-ignore")),
	regexp.MustCompile(cat(`(?i)@ts`, "-expect-error")),
	regexp.MustCompile(cat(`(?i)@ts`, "-nocheck")),
	regexp.MustCompile(cat(`(?i)--no`, "-verify")),
	regexp.MustCompile(cat(`(?i)@Dis`, "abled")),
	regexp.MustCompile(cat(`(?i)@Ig`, "nore")),
	regexp.MustCompile(cat(`(?i)#\s*no`, "qa")),
	regexp.MustCompile(cat(`(?i)shell`, "check", `\s+disable`)),
	regexp.MustCompile(cat(`(?i)clang`, "-format", `\s+off`)),
	regexp.MustCompile(cat(`(?i)prettier`, "-ignore")),
	regexp.MustCompile(cat(`(?i)#pragma\s+warning\s*\(\s*`, "disable")),
	regexp.MustCompile(cat(`(?i)#pragma\s+gcc\s+diagnostic\s+`,
		"ignored")),
	regexp.MustCompile(cat(`(?i)golangci`, "-lint:disable")),
	// The gitleaks inline allow marker hides a secret from the
	// nightly scan; the pinned config also ignores it (REQ-00-159).
	// CheckScanMarker refuses it in every other text file.
	scanAllowMarker,
	regexp.MustCompile(cat(`(?i)\blef`, `thook\s*[:=]`)),
	regexp.MustCompile(cat(`(?i)(?:^|[^a-z0-9_])["']lef`,
		`thook["']\s*=`)),
	regexp.MustCompile(cat(`(?i)(setenv|set_var|putenv)\s*\(\s*`,
		`["']lef`, `thook["']`)),
	regexp.MustCompile(cat(`(?i)\blef`,
		`thook_(exclude|config|bin)\b`)),
}

var suppressionYAML = []*regexp.Regexp{
	regexp.MustCompile(cat(`(?i)(?:^|[^a-z0-9_])["']lef`,
		`thook["']\s*:`)),
}

var suppressionGo = []*regexp.Regexp{
	regexp.MustCompile(
		`(?i)(\b(t|b|tb|tt)|\bsuite\.t\(\))\.skip(f|now)?\(`),
}

// suppressionRust bans lint allowances and ignored tests in Rust.
// rustc accepts spaces between #, !, and [, so the patterns do too,
// and a raw name such as r#allow is the same name. rustFinding runs
// them on the code view, where every comment is spaces, so a comment
// between the tokens is a blank too. cfg and cfg_attr attributes are
// read by rustAttrFinding.
var suppressionRust = []*regexp.Regexp{
	regexp.MustCompile(`#\s*!?\s*\[\s*(r#)?(allow|expect)\s*\(`),
	regexp.MustCompile(cat(`#\s*!?\s*\[\s*(r#)?ig`, `nore\b`)),
	regexp.MustCompile(`#\s*!?\s*\[\s*(r#)?rustfmt\s*::\s*skip\b`),
}

var suppressionJS = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\.skip\(`),
	regexp.MustCompile(`(?i)\.only\(`),
	regexp.MustCompile(cat(`(?i)\bx`, "it", `\(`)),
	regexp.MustCompile(cat(`(?i)\bx`, "describe", `\(`)),
	regexp.MustCompile(cat(`(?i)\bf`, "it", `\(`)),
	regexp.MustCompile(cat(`(?i)\bf`, "describe", `\(`)),
}

var suppressionLits = [][]byte{
	[]byte("lint"), []byte("skip"), []byte("only"),
	[]byte("xit"), []byte("xdescribe"), []byte("fit"),
	[]byte("fdescribe"), []byte("noqa"), []byte("pragma"),
	[]byte("no-verify"), []byte("ignore"), []byte("disable"),
	[]byte("prettier"), []byte("clang"), []byte("ts-"),
	[]byte("golangci"), []byte("allow"), []byte("expect"),
	[]byte(`"-a`), []byte(`'-a`), []byte("flags"),
	[]byte("rustfmt"), []byte("cargo"), []byte("clippy"),
	[]byte("rustc"), []byte("cfg"), []byte("lefthook"),
}

// CheckSuppressions bans suppression tokens in code and config.
func CheckSuppressions(e Entry, r *Report) {
	if !scanText(e.Path) || IsRuleDoc(e.Path) {
		return
	}
	if line, msg, fix := structuredFinding(e); line > 0 {
		r.Fail(e.Path, line, msg, fix)
		return
	}
	lower := bytes.ToLower(e.Content)
	found := false
	for _, lit := range suppressionLits {
		if bytes.Contains(lower, lit) {
			found = true
			break
		}
	}
	if !found {
		return
	}
	// An explicit copy: the switch below appends to it.
	patterns := append([]*regexp.Regexp(nil), suppressionAny...)
	switch extOf(e.Path) {
	case "go":
		patterns = append(patterns, suppressionGo...)
	case "ts", "tsx":
		patterns = append(patterns, suppressionJS...)
	case "yml", "yaml", "json":
		patterns = append(patterns, suppressionYAML...)
	}
	for _, re := range patterns {
		if at := re.FindIndex(e.Content); at != nil {
			tok := strings.TrimSpace(string(e.Content[at[0]:at[1]]))
			tok = tok[:min(len(tok), 40)]
			r.Fail(e.Path, lineAt(e.Content, at[0]),
				fmt.Sprintf("suppression %q is banned", tok), suppressFix)
			return
		}
	}
}

// structuredFinding runs the fail-closed TOML reader, the Rust
// attribute reader, and the simple flag-name rule for shell scripts
// (including scripts/hooks/*.sh) and YAML files. They always run,
// because a banned form can be written without any of the prefilter
// words.
func structuredFinding(e Entry) (int, string, string) {
	switch ext := extOf(e.Path); {
	case ext == "toml":
		f := tomlSuppressed(e.Path, e.Content)
		return f.Line, f.Rule, f.Fix
	case ext == "rs":
		if line, msg := rustFinding(string(e.Content)); line > 0 {
			return line, msg, suppressFix
		}
	case ext == "go" && strings.HasSuffix(baseOf(e.Path), "_test.go"):
		return goTestFileFinding(e.Path, e.Content)
	case ext == "yml" || ext == "yaml" || IsShell(e.Path):
		if line := flagNameFinding(string(e.Content)); line > 0 {
			return line, flagNameMsg, flagNameFix
		}
	}
	return 0, "", ""
}

// suppressFix tells a beginner what to do instead of silencing.
const suppressFix = "fix the warning or the test instead of silencing it"

// LoadDenyList reads the private vault deny-list.
func LoadDenyList(root string) ([]string, error) {
	p := denyListPath(root)
	data, err := os.ReadFile(p)
	if err != nil {
		return nil, fmt.Errorf("the private deny-list is missing")
	}
	data = bytes.TrimPrefix(data, bomUTF8)
	if !utf8.Valid(data) {
		return nil, fmt.Errorf(
			"the private deny-list is not valid UTF-8")
	}
	needles := make([]string, 0, 32)
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		needles = append(needles, strings.ToLower(line))
	}
	if len(needles) == 0 {
		return nil, fmt.Errorf("the private deny-list is empty")
	}
	return needles, nil
}

func denyListPath(root string) string {
	return filepath.Join(vaultPath(root), "policy", "denylist.txt")
}

func vaultPath(root string) string {
	if v, ok := vaultOverrides.Load(filepath.Clean(root)); ok {
		return v.(string)
	}
	vaultDefaultMu.RLock()
	def := vaultDefault
	vaultDefaultMu.RUnlock()
	if def != "" {
		return def
	}
	return filepath.Join(root, "..", "leviathan-meanders-vault")
}

// CheckDenyList scans the path and text for private names.
func CheckDenyList(e Entry, m *denyMatcher, r *Report) {
	if m == nil {
		return
	}
	if m.match(e.Path) {
		r.Fail("{PATH}", 0,
			"a staged path matches the deny-list",
			"rename the path")
		return
	}
	if !IsText(e.Path) && len(e.Content) == 0 {
		return
	}
	if at := m.find(e.Content); at >= 0 {
		r.Fail(e.Path, lineAt(e.Content, at),
			"private deny-list match", "remove the private name")
	}
}

func splitLines(b []byte) []string {
	if len(b) == 0 {
		return nil
	}
	text := string(b)
	if strings.HasSuffix(text, "\n") {
		text = strings.TrimSuffix(text, "\n")
	}
	return strings.Split(text, "\n")
}

func lineAt(b []byte, at int) int {
	at = min(max(at, 0), len(b))
	return bytes.Count(b[:at], []byte{'\n'}) + 1
}
