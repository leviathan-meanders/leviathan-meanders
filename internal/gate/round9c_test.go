// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"strings"
	"testing"
)

// pathOf builds a TOML path from its parts.
func pathOf(parts ...string) *tomlPath {
	p := &tomlPath{}
	for _, s := range parts {
		p.push(s)
	}
	return p
}

// walkLeaves walks v at key k and lists every leaf as path=text.
func walkLeaves(v string) ([]string, bool, string) {
	p := pathOf("k")
	var got []string
	w := leafWalker{src: v, path: p, onLeaf: func(lf tomlLeaf) string {
		got = append(got, p.String()+"="+lf.text)
		return ""
	}}
	ok := w.walk()
	return got, ok, w.msg
}

// TC-115, TC-119: the TOML value walker fails closed on every value
// it cannot read, and reads dotted, quoted, and nested keys.
func TestRound9TOMLWalker(t *testing.T) {
	bad := []string{
		`[ "a ]`, `[ [ ]`, `[ 'a`, `1 }`, `1, 2`, `{ a`, `{ a.`,
		`{ a + 1 }`, `{ = 1 }`, `{ "a = 1 }`, `{ a = 1 x }`, `{`,
		`{ a = }`, ``, `=`,
	}
	for _, v := range bad {
		if _, ok, _ := walkLeaves(v); ok {
			t.Errorf("%q must not be readable", v)
		}
	}
	good := map[string]string{
		`{}`:                               "",
		`{ }`:                              "",
		`{ a = 1, }`:                       "k.a=1",
		`{ "a b" . 'c' = "x" }`:            "k.a b.c=x",
		`{ a = { b = 1 }, c = [ "]" ] }`:   `k.a.b=1;k.c=[ "]" ]`,
		`[ "]", [ 1 ] ]`:                   `k=[ "]", [ 1 ] ]`,
		`{ a = { b = { c = 1 } }, d = 2 }`: "k.a.b.c=1;k.d=2",
	}
	for v, want := range good {
		got, ok, _ := walkLeaves(v)
		if !ok {
			t.Errorf("%q must be readable", v)
			continue
		}
		if s := strings.Join(got, ";"); s != want {
			t.Errorf("%q: got %q, want %q", v, s, want)
		}
	}
}

// TC-115, E-53: the TOML key rules and the risky-value test.
func TestRound9TOMLRules(t *testing.T) {
	cases := []struct {
		key      []string
		text     string
		isString bool
		want     string
	}{
		{nil, "x", true, ""},
		{[]string{"Build", "Rustc"}, "x", true, "a rustc wrapper"},
		{[]string{"build.rustc"}, "x", true, "a rustc wrapper"},
		{[]string{"env", "rustc"}, "1", false, "setting rustc in [env]"},
		{[]string{"env", "GoFlags"}, "x", true, "setting GoFlags"},
		{[]string{"env", "test"}, "false", false, ""},
		{[]string{"features", "test"}, "false", false, ""},
		{[]string{"alias", "test"}, "false", false, ""},
		{[]string{"bin", "x", "test"}, "false", false, "switching tests"},
		{[]string{"lib", "test"}, "false", true, ""},
		{[]string{"lib", "autotests"}, "true", false, ""},
	}
	for _, c := range cases {
		lf := tomlLeaf{text: c.text, isString: c.isString}
		got := keyRuleFinding(pathOf(c.key...), lf)
		if (c.want == "") != (got == "") || !strings.Contains(got, c.want) {
			t.Errorf("%v: got %q, want %q", c.key, got, c.want)
		}
	}
	risky := []struct {
		key   []string
		value string
		want  bool
	}{
		{[]string{"lints", "rust"}, "x", true},
		{[]string{"build", "rustflags"}, "x", true},
		{[]string{"alias", "b"}, "x", true},
		{[]string{"package", "x"}, "{ a = 'skip' x }", true},
		{[]string{"package", "x"}, "{ a = '-Z' x }", true},
		{[]string{"package", "x"}, "{ a = 'b' x }", false},
		{[]string{"package", "my-test"}, "{ a = 'b' x }", true},
	}
	for _, c := range risky {
		if got := riskyValue(pathOf(c.key...), c.value); got != c.want {
			t.Errorf("riskyValue(%v, %q) = %v", c.key, c.value, got)
		}
	}
	p := pathOf("target", "x", "rustflags")
	m := tomlLeafFinding(p, tomlLeaf{text: `["-Zx"]`})
	if !strings.Contains(m, "nightly -Z") {
		t.Errorf("a -Z leaf must fail, got %q", m)
	}
}

// TC-58, TC-10: shebang and geometry edge cases.
func TestRound9ShebangGeometry(t *testing.T) {
	shebang := map[string]string{
		"#!\necho\n":                  "needs a Bash shebang",
		"#!   \necho\n":               "needs a Bash shebang",
		"#!/usr/bin/env\n":            "needs a Bash shebang",
		"#!/usr/bin/env -S\n":         "needs a Bash shebang",
		"#!/usr/bin/env -S bash -e\n": "",
		"#!/bin/sh\n":                 "must run under Bash",
		"":                            "needs a Bash shebang",
	}
	for body, want := range shebang {
		r := &Report{}
		CheckShebang(Entry{Path: "a.sh", Content: []byte(body)}, r)
		got := ""
		if !r.OK() {
			got = r.Findings[0].Rule
		}
		if (want == "") != (got == "") || !strings.Contains(got, want) {
			t.Errorf("%q: got %q, want %q", body, got, want)
		}
	}
	sha := strings.Repeat("ab", 20)
	long := "      - uses: some-owner/some-long-action-name/sub/path@" + sha
	wf := ".github/workflows/a.yml"
	geo := []struct {
		path, body string
		ok         bool
	}{
		{wf, "jobs:\n" + long + "\n", true},
		{wf, "jobs:\n" + long + "x\n", false},
		{"a.yml", "jobs:\n" + long + "\n", false},
		{wf, "x: " + strings.Repeat("y", 80) + "\n", false},
		{"a.sh", strings.Repeat("echo\n", 401), false},
	}
	for _, c := range geo {
		r := &Report{}
		CheckGeometry(Entry{Path: c.path, Content: []byte(c.body)}, r)
		if r.OK() != c.ok {
			t.Errorf("%s %.30q: ok=%v, want %v", c.path, c.body, r.OK(),
				c.ok)
		}
	}
}

// TC-119 round 9: arrays and inline tables nest at most maxNestDepth
// deep together, and the shared path is put back after every value.
// The old shell depth and YAML anchor tests were dropped with those
// readers (REQ-00-104).
func TestRound9TOMLDepthCap(t *testing.T) {
	nest := func(n int) string {
		return "[package]\nx = " + strings.Repeat("{ a = ", n) + "1" +
			strings.Repeat(" }", n) + "\n"
	}
	arr := func(n int) string {
		return "[package]\nx = " + strings.Repeat("[", n) + "1" +
			strings.Repeat("]", n) + "\n"
	}
	mixed := func(n int) string {
		return "[package]\nx = " + strings.Repeat("[{ a = ", n) + "1" +
			strings.Repeat(" }]", n) + "\n"
	}
	runRound9(t, []round9Case{
		{"Cargo.toml", nest(maxNestDepth), ""},
		{"Cargo.toml", nest(maxNestDepth + 1), "nested more than 64"},
		{"Cargo.toml", nest(5000), "nested more than 64"},
		{"Cargo.toml", arr(maxNestDepth), ""},
		{"Cargo.toml", arr(maxNestDepth + 1), "nested more than 64"},
		{"Cargo.toml", arr(100000), "nested more than 64"},
		{"Cargo.toml", mixed(maxNestDepth / 2), ""},
		{"Cargo.toml", mixed(maxNestDepth/2 + 1), "nested more than 64"},
	})
	p := pathOf("a", "rustflags", "cargo_alias_x", "test")
	if p.flags != 2 || p.alias != 1 || p.risky != 3 ||
		p.size != len("a.rustflags.cargo_alias_x.test") {
		t.Fatalf("counters are wrong: %+v", p)
	}
	if p.joinedLower(5) != "" || p.lower(9) != "" || p.lower(-1) != "" {
		t.Error("an out-of-range part must be empty")
	}
	p.cut(0)
	if p.flags != 0 || p.alias != 0 || p.risky != 0 || p.size != 0 ||
		p.last() != "" || p.isFlagKey() || p.lintRest() != -1 {
		t.Fatalf("cut must reset the counters: %+v", p)
	}
	q := pathOf("x")
	if f := tomlValueFinding(q, "{ a = { b = 1 } }"); f != "" ||
		len(q.parts) != 1 {
		t.Fatalf("the path must be put back: %q %v", f, q.parts)
	}
}
