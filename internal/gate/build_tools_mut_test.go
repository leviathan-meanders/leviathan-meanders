// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"reflect"
	"strings"
	"testing"
)

// TC-92: a .yaml workflow is checked as YAML with step isolation.
func TestBTMutYAMLWorkflowExt(t *testing.T) {
	t.Parallel()
	sha := strings.Repeat("a", 64)
	wf := "jobs:\n  x:\n    steps:\n" +
		"      - name: a\n        run: echo '" + sha + "' | sha256sum\n" +
		"      - name: b\n        run: curl https://example.invalid/reindeer\n"
	for _, p := range []string{
		".github/workflows/ci.yaml", ".github/workflows/ci.yml",
	} {
		if r := runBuildToolCheck(p, wf); r.OK() {
			t.Errorf("%s step isolation should fail", p)
		}
	}
}

// TC-99: the env bypass finding names the exact 1-based line.
func TestBTMutEnvBypassLineNumber(t *testing.T) {
	t.Parallel()
	body := "echo hi\n" + "LEFT" + "HOOK=0 git commit\n"
	r := runBuildToolCheck("scripts/x.sh", body)
	if len(r.Findings) != 1 || r.Findings[0].Line != 2 {
		t.Fatalf("want one finding on line 2: %+v", r.Findings)
	}
}

// mutation: collectDLFlags
func TestBTMutCollectDLFlagsHexEdges(t *testing.T) {
	t.Parallel()
	sha := strings.Repeat("ab", 32)
	f := collectDLFlags([]numberedLine{{1, sha}})
	if !f.hexes[sha] || len(f.hexes) != 1 {
		t.Fatalf("whole-line hex not found: %v", f.hexes)
	}
	for _, line := range []string{"x" + sha, sha + "x"} {
		f = collectDLFlags([]numberedLine{{1, line}})
		if len(f.hexes) != 0 {
			t.Errorf("%q: hex inside a name accepted: %v", line, f.hexes)
		}
	}
}

// TC-92: sha256sum without any 64-hex pin is not an explicit pin.
func TestBTMutVerifyWithoutHex(t *testing.T) {
	t.Parallel()
	body := "curl https://example.invalid/reindeer -o r\n" +
		"sha256sum -c r.sum\n"
	if r := runBuildToolCheck("scripts/get.sh", body); r.OK() {
		t.Fatal("sha256sum with no pinned hash should fail")
	}
}

// TC-92: a variable download with no pinned tool in scope passes.
func TestBTMutVarDownloadNoTool(t *testing.T) {
	t.Parallel()
	body := "curl -fsSL \"$URL\" -o out\n"
	if r := runBuildToolCheck("scripts/get.sh", body); !r.OK() {
		t.Fatalf("tool-free variable download failed: %+v", r.Findings)
	}
}

// mutation: stanzaMatch
func TestBTMutStanzaMatch(t *testing.T) {
	t.Parallel()
	st := dlStanza{lines: []numberedLine{{1, "mv out lean"}}}
	if got := stanzaMatch(st, ""); got != "lean" {
		t.Errorf("empty needle: got %q, want lean", got)
	}
	if got := stanzaMatch(st, "out"); got != "out" {
		t.Errorf("needle out: got %q", got)
	}
}

// mutation: collectLogicalLines
func TestBTMutCollectLogicalLines(t *testing.T) {
	t.Parallel()
	bl := func(n int) rawLogical { return rawLogical{num: n, blank: true} }
	ln := func(n int, s string) rawLogical { return rawLogical{num: n, text: s} }
	cases := []struct {
		body string
		want []rawLogical
	}{
		{"# c\nx\n", []rawLogical{ln(2, "x"), bl(3)}},
		{"a\n\nb", []rawLogical{ln(1, "a"), bl(2), ln(3, "b")}},
		{"a \\\n\nb\n", []rawLogical{ln(1, "a  "), bl(2), ln(3, "b"),
			bl(4)}},
		{"a \\", []rawLogical{ln(1, "a  ")}},
	}
	for _, c := range cases {
		got := collectLogicalLines(c.body, false)
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q: got %+v, want %+v", c.body, got, c.want)
		}
	}
}

// mutation: groupBlankStanzas
func TestBTMutGroupBlankStanzas(t *testing.T) {
	t.Parallel()
	a := rawLogical{num: 1, text: "a"}
	cases := [][]rawLogical{
		{a, {num: 2, blank: true}},
		{{num: 1, blank: true}, {num: 2, text: "a"}},
		{a},
	}
	for i, c := range cases {
		got := groupBlankStanzas(c, false)
		if len(got) != 1 || len(got[0].lines) != 1 {
			t.Errorf("case %d: want one 1-line stanza: %+v", i, got)
		}
	}
}

// mutation: isYAMLStepStart
func TestBTMutIsYAMLStepStart(t *testing.T) {
	t.Parallel()
	cases := map[string]bool{
		"-": true, "foo": false, "- name::x": false, "- name: x": true,
	}
	for in, want := range cases {
		if got := isYAMLStepStart(in); got != want {
			t.Errorf("isYAMLStepStart(%q) = %v, want %v", in, got, want)
		}
	}
}

// mutation: isVarDefLine
func TestBTMutIsVarDefLine(t *testing.T) {
	t.Parallel()
	if isVarDefLine("a==b", false) {
		t.Error("a==b is a comparison, not a definition")
	}
	if isVarDefLine("foo::bar", true) {
		t.Error("foo::bar is not a YAML key")
	}
	if !isVarDefLine("foo: bar", true) {
		t.Error("foo: bar should be a YAML variable")
	}
}

// mutation: hasVarRef
func TestBTMutHasVarRef(t *testing.T) {
	t.Parallel()
	cases := map[string]bool{
		"x$": false, "ab": false, "${": true, "x${": true, "$-": false,
	}
	for in, want := range cases {
		if got := hasVarRef(in); got != want {
			t.Errorf("hasVarRef(%q) = %v, want %v", in, got, want)
		}
	}
}

// mutation: envVarValues
func TestBTMutEnvVarValues(t *testing.T) {
	t.Parallel()
	cases := map[string][]string{
		`x"@"=0`: nil,
		`x'@'=0`: nil,
		" @ =0":  nil,
		"'@'=0":  {"0"},
		"@= x":   {""},
	}
	// The tool name is built in parts: the gate refuses it written
	// out whole next to "=" (a hook bypass switch, spec 00 §3.2).
	lh := "left" + "hook"
	name := strings.NewReplacer("@", lh, "^", strings.ToUpper(lh))
	for in, want := range cases {
		in = name.Replace(in)
		got := envVarValues(in, lh)
		if !reflect.DeepEqual(got, want) {
			t.Errorf("envVarValues(%q) = %q, want %q", in, got, want)
		}
	}
}
