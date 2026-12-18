// SPDX-License-Identifier: Apache-2.0
package main

import (
	"context"
	"net/http"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"leviathan-meanders/internal/gate"
)

// secureTestKey sets owner-only permissions on a test vault key: mode
// 0600 on Linux, and no inherited ACEs on Windows so keyACL passes.
func secureTestKey(t *testing.T, path string) {
	t.Helper()
	if runtime.GOOS != "windows" {
		if err := os.Chmod(path, 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}
	u, err := user.Current()
	if err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("icacls", path, "/inheritance:r",
		"/grant:r", u.Username+":(R)").CombinedOutput()
	if err != nil {
		t.Fatalf("icacls: %v: %s", err, out)
	}
}

// checkServeDoneProof runs serve with root and vault and verifies that
// op=done fails without a Tier 2 stamp and passes once signed with cov.
func checkServeDoneProof(t *testing.T, root, vault, cov string) {
	t.Helper()
	if err := os.MkdirAll(root, 0o700); err != nil {
		t.Fatal(err)
	}
	keyPath := filepath.Join(vault, "policy", "gate.key")
	writeFile(t, keyPath, strings.Repeat("k", 32))
	secureTestKey(t, keyPath)
	oldServe := serveFn
	defer func() { serveFn = oldServe }()
	tree := strings.Repeat("a", 64)
	serveFn = func(_ context.Context, addr string,
		h http.Handler) error {
		for _, body := range []string{
			`{"op":"register","agent":"boss","tool":"claude"}`,
			`{"op":"add","agent":"boss","title":"fix"}`,
			`{"op":"claim","agent":"boss","task":"T1","paths":["a.go"]}`,
		} {
			got, err := postCoord(vault, addr, h, body)
			if err != nil || !strings.Contains(got, `"ok":true`) {
				t.Fatalf("setup %s: %s (%v)", body, got, err)
			}
		}
		done := `{"op":"done","agent":"boss","task":"T1","tree":"` +
			tree + `"}`
		got, err := postCoord(vault, addr, h, done)
		if err != nil || !strings.Contains(got, `"ok":false`) ||
			!strings.Contains(got, "no Tier 2 stamp") {
			t.Fatalf("unstamped done must fail: %s (%v)", got, err)
		}
		if err := gate.WriteTier2StampVault(root, vault, tree, cov,
			"windows-amd64-go1.27.5"); err != nil {
			t.Fatal(err)
		}
		got, err = postCoord(vault, addr, h, done)
		if err != nil || !strings.Contains(got, `"ok":true`) ||
			!strings.Contains(got, `"state":"done"`) {
			t.Fatalf("stamped done must pass: %s (%v)", got, err)
		}
		return nil
	}
	if code, _, errs := runCmd("serve", "--coordinator", "boss",
		"--root", root, "--vault", vault, "--addr", testAddr,
		"--idle", "0"); code != 0 {
		t.Fatalf("code %d err %q", code, errs)
	}
}

// TC-276, REQ-00-169: serve wires the signed Tier 2 stamp check so
// op=done is refused without a valid stamp and accepted with one.
func TestServeDoneProof(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "repo")
	vault := filepath.Join(base, "leviathan-meanders-vault")
	checkServeDoneProof(t, root, vault, "96.4")
}

// TC-276, REQ-00-169: serve --vault accepts a custom vault path with
// no sibling leviathan-meanders-vault directory.
func TestServeDoneProofCustomVault(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "repo")
	vault := filepath.Join(base, "custom-vault")
	checkServeDoneProof(t, root, vault, "96.4")
}
