// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVerifyPushTag(t *testing.T) {
	t.Parallel()
	dir, key := attackRepo(t)
	writeAt(t, dir, "a.txt", "1\n")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "a")
	tree, err := LoadCommit(dir, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	rev := Reviews{Author: "author", Waves: []string{"w"},
		Skills: skillRecords(t, dir, tree)}
	if err := writeReceipt(dir, tree, rev, key); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "update-ref", "refs/remotes/origin/main", "HEAD")
	runGit(t, dir, "tag", "-a", "v1", "-m", "release")
	tag := strings.TrimSpace(gitOrFail(t, dir, "rev-parse", "v1"))
	zero := strings.Repeat("0", 40)
	input := "refs/tags/v1 " + tag + " refs/tags/v1 " + zero + "\n"
	if err := VerifyPush(dir, strings.NewReader(input)); err != nil {
		t.Fatalf("a good tag failed: %v", err)
	}
	m, err := loadDeny(dir)
	if err != nil {
		t.Fatal(err)
	}
	head := strings.TrimSpace(gitOrFail(t, dir, "rev-parse", "HEAD"))
	if err := scanTag(dir, head, m); err != nil {
		t.Fatalf("a commit is not a tag: %v", err)
	}
	token := "gh" + "p_" + strings.Repeat("a", 36)
	runGit(t, dir, "tag", "-a", "v2", "-m", "token "+token)
	tag2 := strings.TrimSpace(gitOrFail(t, dir, "rev-parse", "v2"))
	input = "refs/tags/v2 " + tag2 + " refs/tags/v2 " + zero + "\n"
	if err := VerifyPush(dir, strings.NewReader(input)); err == nil {
		t.Fatal("a token in a tag message must fail")
	}
}

func TestVerifyPushErrors(t *testing.T) {
	t.Parallel()
	dir, _ := attackRepo(t)
	writeAt(t, dir, "a.txt", "1\n")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "a")
	head := strings.TrimSpace(gitOrFail(t, dir, "rev-parse", "HEAD"))
	zero := strings.Repeat("0", 40)
	cases := []string{
		"x\n",
		"refs/heads/feature " + head + " refs/heads/feature " +
			zero + "\n",
		"refs/heads/main " + zero + " refs/heads/main " + zero + "\n",
		"",
	}
	for _, input := range cases {
		if err := VerifyPush(dir, strings.NewReader(input)); err == nil {
			t.Errorf("input %q should fail", input)
		}
	}
	upToDate := "refs/heads/main " + head +
		" refs/heads/main " + head + "\n"
	if err := VerifyPush(dir, strings.NewReader(upToDate)); err != nil {
		t.Fatalf("an up-to-date ref should pass: %v", err)
	}
}

func TestCheckWorkflowBlobError(t *testing.T) {
	t.Parallel()
	idx := &Index{SHAs: map[string]string{
		".github/workflows/x.yml": "deadbeef",
	}}
	r := &Report{}
	CheckWorkflows(t.TempDir(), idx, r)
	if r.OK() {
		t.Fatal("a bad workflow blob must fail")
	}
}

func TestFullIndexErrors(t *testing.T) {
	t.Parallel()
	idx := &Index{
		Paths: map[string]bool{"x": true},
		Modes: map[string]string{"x": "100644"},
		SHAs:  map[string]string{"x": "deadbeef"},
	}
	if _, err := FullIndex(t.TempDir(), idx); err == nil {
		t.Fatal("a bad blob must fail")
	}
}

func TestLoadIndexNotRepo(t *testing.T) {
	t.Parallel()
	if _, err := LoadIndex(t.TempDir()); err == nil {
		t.Fatal("a non-repository must fail")
	}
}

func TestBlobAtErrors(t *testing.T) {
	t.Parallel()
	if _, err := blobAt(t.TempDir(), &Index{}, "x"); err == nil {
		t.Fatal("a missing path must fail")
	}
	idx := &Index{SHAs: map[string]string{"x": "deadbeef"}}
	if _, err := blobAt(t.TempDir(), idx, "x"); err == nil {
		t.Fatal("a bad blob must fail")
	}
}

func TestReadBatchBad(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	idx := &Index{Entries: []Entry{{Path: "x",
		NewSHA: "deadbeef"}}}
	shas := []string{"deadbeef"}
	if err := readBatch(dir, shas, []int{0}, 1, idx); err == nil {
		t.Fatal("a missing blob must fail")
	}
	h := bufio.NewReader(strings.NewReader("x commit 1\n"))
	if _, _, err := readBatchHeader(h); err == nil {
		t.Fatal("a commit header must fail")
	}
	h = bufio.NewReader(strings.NewReader("x blob nope\n"))
	if _, _, err := readBatchHeader(h); err == nil {
		t.Fatal("a bad size must fail")
	}
}

func TestCheckLicenseDeleted(t *testing.T) {
	t.Parallel()
	idx := &Index{Entries: []Entry{{Path: "LICENSE", Deleted: true}}}
	r := &Report{}
	CheckLicenseFile(idx, t.TempDir(), r)
	if r.OK() {
		t.Fatal("a deleted LICENSE must fail")
	}
}

func TestCheckCopiesMissing(t *testing.T) {
	t.Parallel()
	r := &Report{}
	CheckCopies("", &Index{SHAs: map[string]string{}}, r)
	if len(r.Findings) != 3 {
		t.Fatalf("want 3 missing rulebooks, got %d", len(r.Findings))
	}
}

func TestReadKeyShort(t *testing.T) {
	vault := t.TempDir()
	useVault(t, vault)
	writeAt(t, vault, "policy/gate.key", "k")
	if _, err := readKey("/repo"); err == nil {
		t.Fatal("a short key must fail")
	}
}

func TestIsRuleDocNonMD(t *testing.T) {
	t.Parallel()
	if IsRuleDoc(".opencode/skills/x/SKILL.go") {
		t.Fatal("only Markdown is a rule doc")
	}
}

func TestIsHookEdges(t *testing.T) {
	t.Parallel()
	if IsHook(".githooks/a/b") || IsHook(".githooks/x.y") ||
		!IsHook(".githooks/x") {
		t.Fatal("hook detection is wrong")
	}
}

func TestCheckShebangEnvNoArg(t *testing.T) {
	t.Parallel()
	r := &Report{}
	CheckShebang(Entry{Path: "x.sh",
		Content: []byte("#!/usr/bin/env\n")}, r)
	if r.OK() {
		t.Fatal("env without an interpreter must fail")
	}
}

func TestVerifyRefBad(t *testing.T) {
	t.Parallel()
	if err := VerifyRef(t.TempDir(), "HEAD"); err == nil {
		t.Fatal("a bad ref must fail")
	}
}

func TestVerifyErrors(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	key := []byte(strings.Repeat("k", 32))
	skills := skillRecords(t, dir, idx)
	rec := Receipt{
		Tree: TreeHash(idx), Verdict: "PASS", Author: "author",
		Gate: "old", Platform: "windows", Waves: []string{"w"},
		Skills: skills,
	}
	rec.MAC = macHex(key, rec.canonical())
	data, err := json.Marshal(rec)
	if err != nil {
		t.Fatal(err)
	}
	p := receiptPath(dir, rec.Tree)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, data, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Verify(dir, idx); err == nil {
		t.Fatal("a stale gate version must fail")
	}
	rec.Gate = gateVersion
	rec.Skills = append([]SkillRecord(nil), skills...)
	rec.Skills[0].Hash = "x"
	rec.MAC = macHex(key, rec.canonical())
	data, _ = json.Marshal(rec)
	if err := os.WriteFile(p, data, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Verify(dir, idx); err == nil {
		t.Fatal("a skill hash mismatch must fail")
	}
	if err := os.Remove(
		filepath.Join(vaultPath(dir), "policy", "skill-pins.txt")); err != nil {
		t.Fatal(err)
	}
	rev := Reviews{Author: "author", Waves: []string{"w"},
		Skills: skills}
	if err := writeReceipt(dir, idx, rev, key); err != nil {
		t.Fatal(err)
	}
	if err := Verify(dir, idx); err == nil {
		t.Fatal("missing skill pins must fail")
	}
}
