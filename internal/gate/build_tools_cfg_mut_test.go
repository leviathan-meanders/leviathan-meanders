// SPDX-License-Identifier: Apache-2.0
package gate

import "testing"

const mutCfgRel = "release:\n  disable: true\n"

func runGRMutCfg(body string) *Report {
	r := &Report{}
	checkGoReleaserConfig("g.yaml", body, r)
	return r
}

func mutCfgOneLine(t *testing.T, r *Report, want int) {
	t.Helper()
	if len(r.Findings) != 1 || r.Findings[0].Line != want {
		t.Fatalf("want one finding on line %d, got %+v", want, r.Findings)
	}
}

// TC-99: lefthook findings name the exact line.
func TestMutCfgLefthookYAMLLines(t *testing.T) {
	t.Parallel()
	r := &Report{}
	checkLefthookYAML("lefthook.yml", "a: 1\nb: [x]\n", r)
	mutCfgOneLine(t, r, 2)
	r = &Report{}
	checkLefthookYAML("lefthook.yml", "a: 1\nskip: true\n", r)
	mutCfgOneLine(t, r, 2)
}

// TC-99: a TOML statement with an empty key is not "invalid TOML".
func TestMutCfgTOMLStmtEmptyKey(t *testing.T) {
	t.Parallel()
	r := &Report{}
	checkTOMLStmt("lefthook.toml", tomlStatement{line: 3, text: "= 1"}, r)
	for _, f := range r.Findings {
		if f.Rule == "invalid TOML in lefthook (REQ-00-093)" {
			t.Fatalf("eq at 0 treated as missing: %+v", r.Findings)
		}
	}
}

// TC-99: a chained inline key is read after the previous '='.
func TestMutCfgInlineTOMLChainedKey(t *testing.T) {
	t.Parallel()
	if got := bannedInlineTOMLKey("{x=skip=1}"); got != "skip" {
		t.Fatalf("bannedInlineTOMLKey = %q, want skip", got)
	}
}

// TC-93: the Buck2 finding names the exact line.
func TestMutCfgBuck2Line(t *testing.T) {
	t.Parallel()
	r := &Report{}
	checkBuck2LocalOnly(".buckconfig", "[x]\nremote_cache = 1\n", r)
	mutCfgOneLine(t, r, 2)
}

// ADR-0006: GoReleaser findings name the exact line.
func TestMutCfgGoReleaserLines(t *testing.T) {
	t.Parallel()
	mutCfgOneLine(t, runGRMutCfg(mutCfgRel+"x: [a]\n"), 3)
	mutCfgOneLine(t, runGRMutCfg(mutCfgRel+"dockers:\n"), 3)
	mutCfgOneLine(t, runGRMutCfg(mutCfgRel+mutCfgRel), 3)
}

// ADR-0006: an open release block is closed at end of input.
func TestMutCfgGoReleaserEndClose(t *testing.T) {
	t.Parallel()
	r := runGRMutCfg("release:\n  draft: true\n")
	mutCfgOneLine(t, r, 1)
	if r.Findings[0].Fix != "set disable: true" {
		t.Fatalf("release not closed by end: %+v", r.Findings)
	}
	r = runGRMutCfg(mutCfgRel + "builds:\n  - id: lm\n")
	mutCfgOneLine(t, r, 3)
	if r.Findings[0].Rule != grBldMsg {
		t.Fatalf("builds not closed by end: %+v", r.Findings)
	}
	mutCfgOneLine(t, runGRMutCfg(mutCfgRel+"builds:\n"), 3)
}

// ADR-0006: release children and items after the first child.
func TestMutCfgGoReleaserReleaseItems(t *testing.T) {
	t.Parallel()
	if r := runGRMutCfg(mutCfgRel + "  - x\n"); !r.OK() {
		t.Fatalf("item after release child failed: %+v", r.Findings)
	}
}

// ADR-0006: builds that are prebuilt pass.
func TestMutCfgGoReleaserBuildsPass(t *testing.T) {
	t.Parallel()
	good := []string{
		"builds:\n  - id: lm\n    builder: prebuilt\n",
		"builds:\n  -\n    builder: prebuilt\n",
		"builds:\n  - builder: prebuilt\n",
		"builds:\n- id: a\n  goos:\n    - linux\n  builder: prebuilt\n",
		"builds:\n- id: a\n  builder: prebuilt\n- id: b\n" +
			"  builder: prebuilt\n",
	}
	for _, b := range good {
		if r := runGRMutCfg(mutCfgRel + b); !r.OK() {
			t.Errorf("%q failed: %+v", b, r.Findings)
		}
	}
}

// ADR-0006: a builder key outside a build item does not count.
func TestMutCfgGoReleaserBuildsFail(t *testing.T) {
	t.Parallel()
	bad := []string{
		"builds:\n builder: prebuilt\n",
		"builds:\n  builder: prebuilt\n",
		"builds:\n  -\n  builder: prebuilt\n",
	}
	for _, b := range bad {
		r := runGRMutCfg(mutCfgRel + b)
		if len(r.Findings) != 1 || r.Findings[0].Rule != grBldMsg {
			t.Errorf("%q: want builds finding, got %+v", b, r.Findings)
		}
	}
}

// mutation: yamlKeyValue
func TestMutCfgYAMLKeyValue(t *testing.T) {
	t.Parallel()
	if v, ok := yamlKeyValue(`"skip": x`, "skip"); !ok || v != "x" {
		t.Fatalf("quoted key: %q %v", v, ok)
	}
	if _, ok := yamlKeyValue(`"rele`, "release"); ok {
		t.Fatal("short quoted text matched")
	}
	if _, ok := yamlKeyValue(`"skip"`, "skip"); ok {
		t.Fatal("quoted key without colon matched")
	}
}

// mutation: unquoteYAML
func TestMutCfgUnquoteYAML(t *testing.T) {
	t.Parallel()
	cases := map[string]string{`""`: "", `"ab"`: "ab", `'a'`: "a",
		`"ab'`: `"ab'`, `"`: `"`}
	for in, want := range cases {
		if got := unquoteYAML(in); got != want {
			t.Errorf("unquoteYAML(%q) = %q, want %q", in, got, want)
		}
	}
}

// mutation: skipQuoted
func TestMutCfgSkipQuoted(t *testing.T) {
	t.Parallel()
	cases := []struct {
		s      string
		triple bool
		want   int
	}{
		{"''", true, 1},
		{"'abc", false, 3},
		{"'''a''", true, 5},
		{"'''x''y'''", true, 9},
		{"'''a''b'c'''", true, 11},
		{"''''''", true, 5},
	}
	for _, c := range cases {
		if got := skipQuoted(c.s, 0, false, c.triple); got != c.want {
			t.Errorf("skipQuoted(%q) = %d, want %d", c.s, got, c.want)
		}
	}
}

// mutation: hasUnquotedAny
func TestMutCfgHasUnquotedAnyFirstChar(t *testing.T) {
	t.Parallel()
	if !hasUnquotedAny("a{", "{}[]") {
		t.Fatal("first set byte not found")
	}
}

// mutation: hasYAMLAnchorOrAlias
func TestMutCfgAnchorOrAlias(t *testing.T) {
	t.Parallel()
	cases := map[string]bool{
		"''&a": false,
		"x &a": false,
		"- &a": true,
		"-":    false,
		"-x":   false,
	}
	for in, want := range cases {
		if got := hasYAMLAnchorOrAlias(in); got != want {
			t.Errorf("hasYAMLAnchorOrAlias(%q) = %v, want %v", in, got, want)
		}
	}
}

// mutation: hasBounded
func TestMutCfgHasBoundedEmpty(t *testing.T) {
	t.Parallel()
	if hasBounded("", "", isNameByte) {
		t.Fatal("empty text matched")
	}
}

// mutation: isASCIILetter
func TestMutCfgIsASCIILetter(t *testing.T) {
	t.Parallel()
	for _, c := range []byte("amz") {
		if !isASCIILetter(c) {
			t.Errorf("%q should be a letter", c)
		}
	}
	for _, c := range []byte("`{A0") {
		if isASCIILetter(c) {
			t.Errorf("%q should not be a letter", c)
		}
	}
}
