// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TC-172, E-106: after the owner approves a new version of a skill
// file, a commit at or before the history line's upto commit still
// passes with the retired version. A later commit, a line without
// upto, a missing line, or a grafts file is refused. Moving a local
// tracking ref changes nothing.
func TestVerifyRefRetiredSkillPin(t *testing.T) {
	dir := buildFixture(t)
	commitAll(t, dir, "root")
	root := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	file := skillFile("spec-compliance-review")
	old := signCommit(t, dir, file)
	writeAt(t, dir, "docs/b.md", "b\n")
	commitAll(t, dir, "next")
	signCommit(t, dir, file)
	pins := filepath.Join(vaultOverride, "policy", "skill-pins.txt")
	data, err := os.ReadFile(pins)
	if err != nil {
		t.Fatal(err)
	}
	writeAt(t, vaultOverride, "policy/skill-pins.txt",
		strings.Replace(string(data), old+"  "+file,
			strings.Repeat("f", 64)+"  "+file, 1))
	check := func(ref string, pass bool, why string) {
		t.Helper()
		err := VerifyRef(dir, ref)
		if pass && err != nil {
			t.Fatalf("%s: want pass, got %v", why, err)
		}
		if !pass && (err == nil ||
			!strings.Contains(err.Error(), "owner-approved")) {
			t.Fatalf("%s: want refused, got %v", why, err)
		}
	}
	hist := "policy/" + pinHistoryFile
	check(root, false, "no history line")
	writeAt(t, vaultOverride, hist, old+"  "+file+"  retired=x\n")
	check(root, false, "a line without upto")
	writeAt(t, vaultOverride, hist, old+"  "+file+"  upto="+root+"\n")
	check(root, true, "the upto commit itself")
	check("HEAD", false, "a commit after the upto commit")
	runGit(t, dir, "update-ref", "refs/remotes/origin/main", "HEAD")
	check("HEAD", false, "a moved tracking ref")
	head := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	writeAt(t, vaultOverride, hist, old+"  "+file+"  upto="+head+"\n")
	check(root, true, "a commit before the upto commit")
	big := strings.Repeat(old+"  "+file+"  upto="+head+"\n",
		maxPinHistory+1)
	writeAt(t, vaultOverride, hist, big)
	check(root, false, "a history list over the cap")
	missing := strings.Repeat("e", len(head))
	writeAt(t, vaultOverride, hist, old+"  "+file+"  upto="+missing+"\n")
	check(root, false, "an upto commit that is not in the repository")
	writeAt(t, vaultOverride, hist, old+"  "+file+"  upto="+head+"\n")
	writeAt(t, dir, ".git/shallow", root+"\n")
	check(root, false, "a shallow file")
	if err := os.Remove(filepath.Join(dir, ".git", "shallow")); err != nil {
		t.Fatal(err)
	}
	writeAt(t, dir, ".git/info/grafts", "\n")
	check(root, false, "a grafts file")
}

// signCommit signs a receipt for HEAD with every skill and returns the
// hash of the given skill file in that commit.
func signCommit(t *testing.T, dir, file string) string {
	t.Helper()
	idx, err := LoadCommit(dir, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	rev := Reviews{Author: "author", Waves: []string{"r"},
		Skills: skillRecords(t, dir, idx)}
	key := []byte(strings.Repeat("k", 32))
	if err := writeReceipt(dir, idx, rev, key); err != nil {
		t.Fatal(err)
	}
	if err := VerifyRef(dir, "HEAD"); err != nil {
		t.Fatal(err)
	}
	h, err := blobHash(dir, idx, file)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func TestIsSkillHash(t *testing.T) {
	if !isSkillHash(strings.Repeat("a", 64)) ||
		isSkillHash(strings.Repeat("A", 64)) ||
		isSkillHash(strings.Repeat("a", 63)) ||
		isSkillHash(strings.Repeat("g", 64)) {
		t.Fatal("isSkillHash is wrong")
	}
}

// TC-172: pin-gate.sh moves a replaced skill pin to the history list
// and leaves the list alone when no skill changed.
func TestPinGateSkillHistory(t *testing.T) {
	dir, pol := pinRepo(t, map[string]string{"readme.md": "doc\n"})
	for i := 0; i < 2; i++ {
		if out, err := runPin(t, dir, "test.bot-1"); err != nil {
			t.Fatalf("pin %d failed: %v\n%s", i, err, out)
		}
	}
	hist := filepath.Join(pol, pinHistoryFile)
	if _, err := os.Stat(hist); err == nil {
		t.Fatal("no skill changed, so there is no history yet")
	}
	writeFile(t, filepath.Join(dir, ".opencode", "skills", "a",
		"SKILL.md"), "# a, version 1\n")
	runGit(t, dir, "add", "-A")
	if out, err := runPin(t, dir, "owner"); err != nil {
		t.Fatalf("pin failed: %v\n%s", err, out)
	}
	if _, err := os.Stat(hist); err == nil {
		t.Fatal("with no HEAD yet, there is nothing to keep")
	}
	old := strings.Fields(readText(t,
		filepath.Join(pol, "skill-pins.txt")))[0]
	commitAll(t, dir, "one")
	head := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	if out, err := runPin(t, dir, "owner"); err != nil {
		t.Fatalf("pin failed: %v\n%s", err, out)
	}
	if _, err := os.Stat(hist); err == nil {
		t.Fatal("with HEAD but no skill change, nothing is kept")
	}
	writeFile(t, filepath.Join(dir, ".opencode", "skills", "a",
		"SKILL.md"), "# a, version 2\n")
	runGit(t, dir, "add", "-A")
	if out, err := runPin(t, dir, "owner"); err != nil {
		t.Fatalf("pin failed: %v\n%s", err, out)
	}
	got := readText(t, hist)
	want := old + "  .opencode/skills/a/SKILL.md  upto=" + head +
		"  retired="
	if !strings.HasPrefix(got, want) || strings.Count(got, "\n") != 1 {
		t.Fatalf("history is wrong:\n%s", got)
	}
	useVault(t, filepath.Dir(pol))
	got2 := loadPinHistory(dir)
	if len(got2) != 1 || got2[0].hash != old || got2[0].upto != head {
		t.Fatalf("the gate must read the retired pin back: %v", got2)
	}
}
