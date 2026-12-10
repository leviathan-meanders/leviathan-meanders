// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckEncoding(t *testing.T) {
	cases := []struct {
		name    string
		content []byte
		fail    bool
	}{
		{"plain", []byte("ok\n"), false},
		{"bom", []byte{0xEF, 0xBB, 0xBF, 'x'}, true},
		{"crlf", []byte("a\r\n"), true},
		{"nul", []byte("a\x00b"), true},
		{"badutf8", []byte{0xff, 0xfe}, true},
	}
	for _, c := range cases {
		r := &Report{}
		CheckEncoding(Entry{Path: "x.go", Content: c.content}, r)
		if c.fail == r.OK() {
			t.Errorf("%s: want fail=%v", c.name, c.fail)
		}
	}
}

func TestCheckGeometry(t *testing.T) {
	long := strings.Repeat("x\n", 401)
	r := &Report{}
	CheckGeometry(Entry{Path: "x.go", Content: []byte(long)}, r)
	if r.OK() {
		t.Fatal("401 lines should fail")
	}
	r = &Report{}
	CheckGeometry(Entry{Path: "x.md", Content: []byte(long)}, r)
	if !r.OK() {
		t.Fatalf("markdown should pass: %v", r.Findings)
	}
	wide := strings.Repeat("x", 81) + "\n"
	r = &Report{}
	CheckGeometry(Entry{Path: "x.go", Content: []byte(wide)}, r)
	if r.OK() {
		t.Fatal("81 chars should fail")
	}
}

func TestIsSPDX(t *testing.T) {
	cases := []struct {
		line string
		ok   bool
	}{
		{"// SPDX-License-Identifier: Apache-2.0", true},
		{"# SPDX-License-Identifier: Apache-2.0", true},
		{"/* SPDX-License-Identifier: Apache-2.0 */", true},
		{"<!-- SPDX-License-Identifier: Apache-2.0 -->", true},
		{"// not SPDX-License-Identifier: Apache-2.0", false},
		{"// SPDX-License-Identifier: MIT", false},
	}
	for _, c := range cases {
		if got := isSPDX(c.line); got != c.ok {
			t.Errorf("%q: got %v", c.line, got)
		}
	}
}

func TestCheckLicense(t *testing.T) {
	head := "// SPDX-License-Identifier: Apache-2.0\n"
	r := &Report{}
	CheckLicense(Entry{Path: "x.go", Content: []byte(head)}, r)
	if !r.OK() {
		t.Fatalf("header should pass: %v", r.Findings)
	}
	r = &Report{}
	CheckLicense(Entry{Path: "x.go", Content: []byte("package x\n")}, r)
	if r.OK() {
		t.Fatal("missing header should fail")
	}
	spoof := "// not SPDX-License-Identifier: Apache-2.0\n"
	r = &Report{}
	CheckLicense(Entry{Path: "x.go", Content: []byte(spoof)}, r)
	if r.OK() {
		t.Fatal("spoofed header should fail")
	}
}

func TestCheckShebang(t *testing.T) {
	cases := []struct {
		body string
		fail bool
	}{
		{"#!/usr/bin/env bash\n", false},
		{"#!/bin/bash\n", false},
		{"#!/usr/bin/env -S bash\n", false},
		{"#!/bin/sh\n", true},
		{"#!/usr/bin/env python3\n", true},
		{"#!/usr/bin/env python3 # /bin/sh\n", true},
		{"echo hi\n", true},
	}
	for _, c := range cases {
		r := &Report{}
		CheckShebang(Entry{Path: "x.sh",
			Content: []byte(c.body)}, r)
		if c.fail == r.OK() {
			t.Errorf("%q: want fail=%v", c.body, c.fail)
		}
	}
}

func TestCheckShell(t *testing.T) {
	body := []byte("run: pw" + "sh build\n")
	r := &Report{}
	CheckShell(Entry{Path: "ci.yml", Content: body}, r)
	if r.OK() {
		t.Fatal("config should fail")
	}
	r = &Report{}
	CheckShell(Entry{Path: "docs/x.md", Content: body}, r)
	if !r.OK() {
		t.Fatalf("markdown should pass: %v", r.Findings)
	}
	r = &Report{}
	CheckShell(Entry{Path: "AGENTS.md", Content: body}, r)
	if !r.OK() {
		t.Fatalf("rule doc should pass: %v", r.Findings)
	}
}

func TestCheckSuppressions(t *testing.T) {
	goBad := []string{
		"// no" + "lint",
		"// No" + "Lint",
		"tt." + "Skip(",
		"b." + "Skip()",
		"@ts" + "-nocheck",
		"# no" + "qa",
		"# NO" + "QA",
		"#pragma warning(" + "disable: 1234)",
		"// prettier" + "-ignore",
	}
	for _, body := range goBad {
		r := &Report{}
		CheckSuppressions(Entry{Path: "x.go",
			Content: []byte(body + "\n")}, r)
		if r.OK() {
			t.Errorf("%q should fail in Go", body)
		}
	}
	tsBad := []string{
		"it." + "skip(",
		"test." + "only(",
		"fit(",
		"xdescribe(",
	}
	for _, body := range tsBad {
		r := &Report{}
		CheckSuppressions(Entry{Path: "x.tsx",
			Content: []byte(body + "\n")}, r)
		if r.OK() {
			t.Errorf("%q should fail in TypeScript", body)
		}
	}
	good := []string{
		"func exit() {}",
		"// fit the model to the data",
		"// fit( is a TypeScript token only",
		"list.Skip(3)",
	}
	for _, body := range good {
		r := &Report{}
		CheckSuppressions(Entry{Path: "x.go",
			Content: []byte(body + "\n")}, r)
		if !r.OK() {
			t.Errorf("%q should pass in Go: %v",
				body, r.Findings)
		}
	}
}

func TestCheckSecrets(t *testing.T) {
	aws := "AWS_SECRET" + "_ACCESS_KEY=abc\n"
	r := &Report{}
	CheckSecrets(Entry{Path: "x.go", Content: []byte(aws)}, r)
	if r.OK() {
		t.Fatal("uppercase AWS key should fail")
	}
	stripe := "sk_" + "live_" + strings.Repeat("a", 24)
	r = &Report{}
	CheckSecrets(Entry{Path: "x.go",
		Content: []byte(stripe + "\n")}, r)
	if r.OK() {
		t.Fatal("Stripe live key should fail")
	}
	token := "gh" + "p_" + strings.Repeat("a", 36)
	r = &Report{}
	CheckSecrets(Entry{Path: "assets/" + token + ".png"}, r)
	if r.OK() || r.Findings[0].Path != "{PATH}" {
		t.Fatalf("binary path token should fail redacted: %+v",
			r.Findings)
	}
	r = &Report{}
	CheckSecrets(Entry{Path: "x.go",
		Content: []byte("c:" + `\Use` + `rs\bob` + "\n")}, r)
	if r.OK() {
		t.Fatal("lowercase home path should fail")
	}
	r = &Report{}
	CheckSecrets(Entry{Path: "x.go",
		Content: []byte("C:" + "/" + "Users/bob\n")}, r)
	if r.OK() {
		t.Fatal("forward-slash home path should fail")
	}
	good := []string{
		"~/leviathan-meanders/cache",
		"https://example.com/home/getting-started",
	}
	for _, body := range good {
		r = &Report{}
		CheckSecrets(Entry{Path: "x.md",
			Content: []byte(body + "\n")}, r)
		if !r.OK() {
			t.Errorf("%q should pass: %v", body, r.Findings)
		}
	}
	escaped := "C:" + `\\Users\\bob`
	r = &Report{}
	CheckSecrets(Entry{Path: "x.go",
		Content: []byte(escaped + "\n")}, r)
	if r.OK() {
		t.Fatal("escaped Windows path should fail")
	}
}

func TestCheckSecretsBinaryContent(t *testing.T) {
	r := &Report{}
	CheckSecrets(Entry{Path: "x.png",
		Content: []byte("AWS_SECRET" + "_ACCESS_KEY=x")}, r)
	if r.OK() {
		t.Fatal("binary content must be scanned too")
	}
}

func TestLoadDenyList(t *testing.T) {
	dir := t.TempDir()
	vaultOverride = dir
	t.Cleanup(func() { vaultOverride = "" })
	p := filepath.Join(dir, "policy", "denylist.txt")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	body := "\xEF\xBB\xBFPrivate.EXAMPLE\n# note\n"
	writeFile(t, p, body)
	needles, err := LoadDenyList(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(needles) != 1 || needles[0] != "private.example" {
		t.Fatalf("bad needles: %v", needles)
	}
	if err := os.Remove(p); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadDenyList(dir); err == nil {
		t.Fatal("missing list should fail")
	}
	writeFile(t, p, "# only a comment\n")
	if _, err := LoadDenyList(dir); err == nil {
		t.Fatal("empty list should fail")
	}
	if err := os.WriteFile(p, []byte{0xff, 0xfe}, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadDenyList(dir); err == nil {
		t.Fatal("invalid UTF-8 should fail")
	}
}

func TestDenyMatcher(t *testing.T) {
	m, err := newDenyMatcher([]string{"private.example"})
	if err != nil {
		t.Fatal(err)
	}
	if !m.match("PRIVATE.EXAMPLE") {
		t.Fatal("matcher should ignore case")
	}
	if m.match("clean text") {
		t.Fatal("clean text should not match")
	}
	suffix, err := newDenyMatcher([]string{"abcde", "bc"})
	if err != nil {
		t.Fatal(err)
	}
	if !suffix.match("abc") {
		t.Fatal("a suffix match through the fail chain must count")
	}
	many := make([]string, maxDenyEntries+1)
	if _, err := newDenyMatcher(many); err == nil {
		t.Fatal("oversize list should fail")
	}
	long := strings.Repeat("a", maxDenyNeedle+1)
	if _, err := newDenyMatcher([]string{long}); err == nil {
		t.Fatal("oversize name should fail")
	}
	if _, err := newDenyMatcher(nil); err == nil {
		t.Fatal("empty list should fail")
	}
	if _, err := newDenyMatcher([]string{"日本"}); err == nil {
		t.Fatal("non-ASCII names should fail closed")
	}
}

func TestCheckDenyList(t *testing.T) {
	m, err := newDenyMatcher([]string{"private.example"})
	if err != nil {
		t.Fatal(err)
	}
	r := &Report{}
	CheckDenyList(Entry{Path: "docs/private.example.md"}, m, r)
	if r.OK() || r.Findings[0].Path != "{PATH}" {
		t.Fatalf("path should be redacted: %+v", r.Findings)
	}
	var out strings.Builder
	r.Print(&out)
	if strings.Contains(out.String(), "private.example") {
		t.Fatal("output leaked the deny-list name")
	}
	r = &Report{}
	CheckDenyList(Entry{Path: "ok.md",
		Content: []byte("a\nprivate.example\n")}, m, r)
	if r.OK() || r.Findings[0].Line != 2 {
		t.Fatalf("content should fail at line 2: %+v",
			r.Findings)
	}
	r = &Report{}
	CheckDenyList(Entry{Path: "ok.md"}, nil, r)
	if !r.OK() {
		t.Fatal("nil matcher should pass")
	}
}

func TestReportRedaction(t *testing.T) {
	r := &Report{Sensitive: func(string) bool { return true }}
	r.Fail("private.example.md", 1, "rule",
		"chmod private.example.md")
	var out strings.Builder
	r.Print(&out)
	if strings.Contains(out.String(), "private.example") {
		t.Fatal("sensitive path must be redacted in path and fix")
	}
	if !strings.Contains(out.String(), "{PATH}") {
		t.Fatal("redaction marker is missing")
	}
}

func TestDenyListPathDefault(t *testing.T) {
	vaultOverride = ""
	t.Cleanup(func() { vaultOverride = "" })
	got := denyListPath("/repo")
	want := filepath.Join("/repo", "..", "leviathan-meanders-vault",
		"policy", "denylist.txt")
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
	vaultOverride = "/vault"
	if got := denyListPath("/repo"); got !=
		filepath.Join("/vault", "policy", "denylist.txt") {
		t.Fatalf("bad vault path: %q", got)
	}
}

func TestSplitLines(t *testing.T) {
	if got := splitLines(nil); got != nil {
		t.Fatal("nil input should be nil")
	}
	if got := splitLines([]byte("a\nb\n")); len(got) != 2 {
		t.Fatalf("bad split: %v", got)
	}
}
