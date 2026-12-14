// Copyright 2026 The Leviathan Meanders Authors.
// SPDX-License-Identifier: Apache-2.0

package gate

import (
	"strconv"
	"strings"
	"testing"
)

// treeAt returns big files, none over the blob cap, that bring the
// clean base up to exactly total bytes.
func treeAt(total int64) []untrustedFile {
	var base int64
	for _, f := range cleanBase() {
		base += int64(len(f.content))
	}
	left := total - base
	var out []untrustedFile
	for i := 0; left > 0; i++ {
		n := min(left, maxUntrustedBlob)
		out = append(out, untrustedFile{
			path: "big/" + strconv.Itoa(i) + ".bin", size: n})
		left -= n
	}
	return out
}

// hasRule reports whether any finding's rule contains want.
func hasRule(r *Report, want string) bool {
	for _, f := range r.Findings {
		if strings.Contains(f.Rule, want) {
			return true
		}
	}
	return false
}

// TC-218, REQ-00-126: a tree of exactly 2 GB passes; one byte more is
// refused by the tree cap itself, with a known change list.
func TestUntrustedTreeCapBoundary(t *testing.T) {
	changed := []string{"docs/guide.md"}
	if r := runUntrusted(treeAt(maxUntrustedTree), changed); !r.OK() {
		t.Fatalf("a tree of exactly the cap was refused: %+v",
			r.Findings)
	}
	r := runUntrusted(treeAt(maxUntrustedTree+1), changed)
	if !hasRule(r, "over 2 GB") {
		t.Fatalf("a tree one byte over the cap passed: %+v",
			r.Findings)
	}
}

// TC-218: a file of exactly 50 MB passes; content longer than the
// stated size is measured by its content.
func TestUntrustedBlobCapBoundary(t *testing.T) {
	changed := []string{"a.bin"}
	r := runUntrusted([]untrustedFile{{path: "a.bin",
		size: maxUntrustedBlob}}, changed)
	if !r.OK() {
		t.Fatalf("a file of exactly the cap was refused: %+v",
			r.Findings)
	}
	idx := untrustedIndex(cleanBase(), changed)
	idx.Entries = append(idx.Entries, Entry{Path: "a.bin", Size: 1,
		NewMode: "100644",
		Content: make([]byte, maxUntrustedBlob+1)})
	r = &Report{}
	CheckUntrusted(idx, r)
	if !hasRule(r, "over 50 MB") {
		t.Fatalf("content over the cap passed: %+v", r.Findings)
	}
}

// TC-218: the hook token rule fires for a changed scripts/hooks file
// and never for an unchanged hook file holding the token.
func TestUntrustedHookTokenChangedOnly(t *testing.T) {
	hook := []untrustedFile{{path: "scripts/hooks/x.sh",
		content: "lm-gate check --no-compile\n"}}
	r := runUntrusted(hook, []string{"scripts/hooks/x.sh"})
	if !hasRule(r, "--no-compile") {
		t.Errorf("a changed hook with the token passed: %+v",
			r.Findings)
	}
	r = runUntrusted(hook, []string{"docs/guide.md"})
	if hasRule(r, "--no-compile") {
		t.Errorf("an unchanged hook was judged: %+v", r.Findings)
	}
}

// TC-203, TC-204: tracked cache folders and configs are refused in any
// letter case.
func TestUntrustedCaseVariants(t *testing.T) {
	var cases []failCase
	for _, p := range []string{".CACHE/go-build/x",
		".cache/go-mod/m/x"} {
		cases = append(cases, failCase{name: "cache " + p,
			extra: []untrustedFile{{path: p}}, want: p})
	}
	for _, p := range []string{".CLAUDE/x.json", ".MCP.json",
		"UI/PNPM-LOCK.YAML", "Rust-Toolchain.toml"} {
		cases = append(cases, failCase{name: "config " + p,
			changed: []string{p}, want: p})
	}
	checkFails(t, cases)
}
