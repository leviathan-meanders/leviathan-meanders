// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"bufio"
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckCacheEntryCap(t *testing.T) {
	dir := t.TempDir()
	writeAt(t, dir, ".cache/a", "a")
	r := &Report{}
	checkCache(dir, r, 1000, 0)
	if r.OK() {
		t.Fatal("entry cap should fail")
	}
}

func TestQuotePath(t *testing.T) {
	if got := quotePath("a\tb"); got != "\"a\\tb\"" {
		t.Fatalf("got %q", got)
	}
	if got := quotePath("docs/x.md"); got != "docs/x.md" {
		t.Fatalf("got %q", got)
	}
}

func TestPrintZeroLine(t *testing.T) {
	r := &Report{}
	r.Fail("x", 0, "rule", "")
	var out strings.Builder
	r.Print(&out)
	if !strings.Contains(out.String(), "GATE FAIL: x: rule") {
		t.Fatalf("bad output: %q", out.String())
	}
}

func TestIsRuleDoc(t *testing.T) {
	if !IsRuleDoc(".opencode/skills/x/SKILL.md") {
		t.Fatal("skill doc should be a rule doc")
	}
	if IsRuleDoc("docs/x.md") {
		t.Fatal("plain doc is not a rule doc")
	}
}

func TestCheckNameContainers(t *testing.T) {
	for _, p := range []string{
		"docker-compose.yml", "Containerfile.dev", "Dockerfile.ci",
	} {
		r := &Report{}
		CheckName(Entry{Path: p}, r)
		if r.OK() {
			t.Errorf("%s should fail", p)
		}
	}
}

func TestReadBatchHeaderBad(t *testing.T) {
	r := bufio.NewReader(bytes.NewBufferString("bad\n"))
	if _, _, err := readBatchHeader(r); err == nil {
		t.Fatal("bad header should fail")
	}
}

func TestCheckDenyListBinaryPath(t *testing.T) {
	m, err := newDenyMatcher([]string{"private.example"})
	if err != nil {
		t.Fatal(err)
	}
	r := &Report{}
	CheckDenyList(Entry{Path: "x.png",
		Content: []byte("private.example")}, m, r)
	if r.OK() {
		t.Fatal("binary content must be scanned too")
	}
}

func TestCheckSpecsIgnoresOtherFiles(t *testing.T) {
	idx := &Index{Entries: []Entry{{
		Path: "docs/x.md", Content: []byte("# not a spec\n"),
	}}}
	r := &Report{}
	CheckSpecs(idx, r)
	if !r.OK() {
		t.Fatalf("docs should be skipped: %v", r.Findings)
	}
}

func TestCheckLicenseSkipsDocs(t *testing.T) {
	r := &Report{}
	CheckLicense(Entry{Path: "x.md", Content: []byte("no header")}, r)
	if !r.OK() {
		t.Fatal("doc should be skipped")
	}
}

func TestDeletedEntriesSkip(t *testing.T) {
	e := Entry{Path: "x.go", Deleted: true}
	r := &Report{}
	CheckSize(e, r)
	CheckMode(e, r)
	if !r.OK() {
		t.Fatalf("deleted entries should skip: %v", r.Findings)
	}
}

func TestCheckShebangSkipsGo(t *testing.T) {
	r := &Report{}
	CheckShebang(Entry{Path: "x.go", Content: []byte("package x\n")}, r)
	if !r.OK() {
		t.Fatal("Go files have no shebang rule")
	}
}

func TestCheckFunctionsSkipsOther(t *testing.T) {
	r := &Report{}
	CheckFunctions(Entry{Path: "x.md", Content: []byte("x\n")}, r)
	if !r.OK() {
		t.Fatal("docs have no function rule")
	}
}

func TestDenyListVault(t *testing.T) {
	vaultOverride = filepath.Join("x", "y")
	t.Cleanup(func() { vaultOverride = "" })
	if got := denyListPath("/repo"); got !=
		filepath.Join("x", "y", "policy", "denylist.txt") {
		t.Fatalf("got %q", got)
	}
}

func TestHookDetection(t *testing.T) {
	if !IsHook(".githooks/pre-commit") {
		t.Fatal("a hook should be a hook")
	}
	if IsHook(".githooks/README.md") ||
		IsHook(".githooks/lib.sh") {
		t.Fatal("docs and libs are not hooks")
	}
}
