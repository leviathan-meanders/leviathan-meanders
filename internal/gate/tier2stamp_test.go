// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// stampRoot makes a repo root with a vault key beside it.
func stampRoot(t *testing.T) string {
	t.Helper()
	base := t.TempDir()
	root := filepath.Join(base, "repo")
	key := filepath.Join(base, "leviathan-meanders-vault", "policy",
		"gate.key")
	writeAt(t, filepath.Dir(key), "gate.key", strings.Repeat("k", 32))
	if err := os.MkdirAll(root, 0o700); err != nil {
		t.Fatal(err)
	}
	return root
}

// TC-222: a stamp holds only for its own tree and context, and any
// edit, forgery, or bad value makes Tier 2 run in full.
func TestTier2StampRoundTripAndRefusals(t *testing.T) {
	t.Parallel()
	root := stampRoot(t)
	tree, ctx := strings.Repeat("a", 64), "linux-amd64-go1.27.5"
	if err := WriteTier2Stamp(root, tree, "96.4", ctx); err != nil {
		t.Fatal(err)
	}
	if cov, err := CheckTier2Stamp(root, tree, ctx); err != nil ||
		cov != "96.4" {
		t.Fatalf("round trip: %q %v", cov, err)
	}
	refuse := func(name, tr, cx, want string) {
		t.Helper()
		if _, err := CheckTier2Stamp(root, tr, cx); err == nil ||
			!strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want %q", name, err, want)
		}
	}
	refuse("other tree", strings.Repeat("b", 64), ctx, "no Tier 2 stamp")
	refuse("other context", tree, "windows-amd64-go1.27.5",
		"does not match")
	refuse("bad tree", "../x", ctx, "64 lower-case hex")
	refuse("bad context", tree, "a b", "may not")
	p := tier2StampPath(root, tree)
	raw, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	forged := strings.Replace(string(raw), "|96.4|", "|99.9|", 1)
	writeAt(t, filepath.Dir(p), filepath.Base(p), forged)
	refuse("forged coverage", tree, ctx, "signature is wrong")
	writeAt(t, filepath.Dir(p), filepath.Base(p), "junk\n")
	refuse("junk stamp", tree, ctx, "does not match")
	dirTree := strings.Repeat("f", 64)
	if err := os.MkdirAll(tier2StampPath(root, dirTree),
		0o700); err != nil {
		t.Fatal(err)
	}
	refuse("unreadable dir stamp", dirTree, ctx, "cannot be read")
}

// TC-222: bad values are never written, and no key means no stamp.
func TestTier2StampWriteRefusals(t *testing.T) {
	t.Parallel()
	root := stampRoot(t)
	tree, ctx := strings.Repeat("a", 64), "ctx"
	for _, c := range []struct{ tree, cov, ctx, want string }{
		{tree, "", ctx, "coverage is missing"},
		{tree, "96", ctx, "look like 96.4"},
		{"x", "96.4", ctx, "64 lower-case hex"},
		{tree, "96.4", "a|b", "may not"},
		{tree, "94.9", ctx, "below 95.0%"},
		{tree, "50.0", ctx, "below 95.0%"},
	} {
		if err := WriteTier2Stamp(root, c.tree, c.cov, c.ctx); err == nil ||
			!strings.Contains(err.Error(), c.want) {
			t.Errorf("%+v: got %v", c, err)
		}
	}
	bare := filepath.Join(t.TempDir(), "repo")
	if err := WriteTier2Stamp(bare, tree, "96.4", ctx); err == nil {
		t.Error("no vault key must mean no stamp")
	}
	if _, err := CheckTier2Stamp(bare, tree, ctx); err == nil {
		t.Error("no vault key must mean no stamp check pass")
	}
}

// TC-222: a validly signed stamp below the 95.0% floor is refused,
// so Tier 2 runs in full.
func TestTier2StampLowCoverageRefused(t *testing.T) {
	t.Parallel()
	root := stampRoot(t)
	tree, ctx := strings.Repeat("d", 64), "ctx"
	key, err := readKey(root)
	if err != nil {
		t.Fatal(err)
	}
	msg := tier2StampMsg(tree, "80.0", ctx)
	p := tier2StampPath(root, tree)
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		t.Fatal(err)
	}
	body := msg + "|" + macHex(key, msg) + "\n"
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := CheckTier2Stamp(root, tree, ctx); err == nil ||
		!strings.Contains(err.Error(), "below 95.0%") {
		t.Fatalf("a low stamp must be refused: %v", err)
	}
}

// TC-222: the floor is inclusive: 95.0 and 100.0 write and check.
func TestTier2StampFloorEdge(t *testing.T) {
	t.Parallel()
	root := stampRoot(t)
	for i, cov := range []string{"95.0", "100.0"} {
		tree := strings.Repeat(string(rune('e'+i)), 64)
		if err := WriteTier2Stamp(root, tree, cov, "ctx"); err != nil {
			t.Fatalf("%s: write: %v", cov, err)
		}
		got, err := CheckTier2Stamp(root, tree, "ctx")
		if err != nil || got != cov {
			t.Errorf("%s: check = %q, %v", cov, got, err)
		}
	}
}

// TC-276: the board's check accepts a signed stamp for the tree from
// any machine context, and refuses a missing, junk, or forged stamp.
func TestVerifyTier2Tree(t *testing.T) {
	t.Parallel()
	root := stampRoot(t)
	tree := strings.Repeat("c", 64)
	if err := WriteTier2Stamp(root, tree, "97.1",
		"windows-amd64-go1.27.5"); err != nil {
		t.Fatal(err)
	}
	if cov, err := VerifyTier2Tree(root, tree); err != nil ||
		cov != "97.1" {
		t.Fatalf("a signed stamp must pass: %q %v", cov, err)
	}
	refuse := func(name, tr, want string) {
		t.Helper()
		if _, err := VerifyTier2Tree(root, tr); err == nil ||
			!strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want %q", name, err, want)
		}
	}
	refuse("bad tree", "../x", "64 lower-case hex")
	refuse("no stamp", strings.Repeat("d", 64), "no Tier 2 stamp")
	p := tier2StampPath(root, tree)
	raw, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	forged := strings.Replace(string(raw), "windows", "linux", 1)
	writeAt(t, filepath.Dir(p), filepath.Base(p), forged)
	refuse("forged context", tree, "signature is wrong")
	writeAt(t, filepath.Dir(p), filepath.Base(p), "junk\n")
	refuse("junk stamp", tree, "does not match")
	dirTree := strings.Repeat("f", 64)
	if err := os.MkdirAll(tier2StampPath(root, dirTree),
		0o700); err != nil {
		t.Fatal(err)
	}
	refuse("unreadable dir stamp", dirTree, "cannot be read")
}
