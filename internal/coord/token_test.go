// SPDX-License-Identifier: Apache-2.0
package coord

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

const goodToken = "0123456789abcdef0123456789abcdef" +
	"0123456789abcdef0123456789abcdef"

func TestLoadOrCreateTokenNew(t *testing.T) {
	path := filepath.Join(t.TempDir(), "coord", "token")
	tok, err := LoadOrCreateToken(path)
	if err != nil {
		t.Fatal(err)
	}
	if !validToken(tok) {
		t.Fatalf("new token is not 64 lowercase hex: len %d", len(tok))
	}
	again, err := LoadOrCreateToken(path)
	if err != nil || !TokenEqual(tok, again) {
		t.Fatalf("second load gave a different token: %v", err)
	}
}

func TestLoadOrCreateTokenExisting(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	good := write("good", goodToken+"\r\n")
	tok, err := LoadOrCreateToken(good)
	if err != nil || tok != goodToken {
		t.Fatalf("got %v", err)
	}
	bad := []string{
		write("upper", strings.ToUpper(goodToken)),
		write("short", goodToken[:63]),
		write("big", strings.Repeat("a", 2000)),
		write("nonhex", "g"+goodToken[1:]),
		filepath.Join(dir, "a\x00b"),
	}
	for _, p := range bad {
		_, err := LoadOrCreateToken(p)
		if err == nil || !strings.Contains(err.Error(), "is damaged") {
			t.Errorf("%q: got %v, want damaged", filepath.Base(p), err)
		}
	}
}

func TestLoadOrCreateTokenFailures(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "file")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := LoadOrCreateToken(filepath.Join(file, "sub", "token"))
	if err == nil || !strings.Contains(err.Error(), "token folder") {
		t.Fatalf("mkdir: got %v", err)
	}
	oldRand := randRead
	t.Cleanup(func() { randRead = oldRand })
	randRead = func([]byte) (int, error) {
		return 0, errors.New("no entropy")
	}
	_, err = LoadOrCreateToken(filepath.Join(dir, "r"))
	if err == nil || !strings.Contains(err.Error(), "random token") {
		t.Fatalf("rand: got %v", err)
	}
}

func TestLoadOrCreateTokenOpen(t *testing.T) {
	dir := t.TempDir()
	race := filepath.Join(dir, "race")
	open := func(p string, _ int, _ fs.FileMode) (*os.File, error) {
		switch filepath.Base(p) {
		case "race":
			werr := os.WriteFile(p, []byte(goodToken), 0o600)
			return nil, errors.Join(fs.ErrExist, werr)
		case "fail":
			return nil, errors.New("denied")
		}
		target := filepath.Join(dir, "other")
		if filepath.Base(p) == "write" {
			target = p
		}
		f, err := os.Create(target)
		if err != nil {
			return nil, err
		}
		return f, f.Close()
	}
	old := openFile
	t.Cleanup(func() { openFile = old })
	openFile = open
	tok, err := LoadOrCreateToken(race)
	if err != nil || tok != goodToken {
		t.Fatalf("race: got %v", err)
	}
	cases := []struct{ name, want string }{
		{"fail", "cannot create token file"},
		{"write", "cannot write token file"},
		{"gone", "cannot write token file"},
	}
	for _, c := range cases {
		_, err := LoadOrCreateToken(filepath.Join(dir, c.name))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v, want %q", c.name, err, c.want)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "write")); err == nil {
		t.Fatal("a failed write left the token file behind")
	}
}

func TestTokenEqual(t *testing.T) {
	if !TokenEqual(goodToken, goodToken) {
		t.Fatal("equal tokens differ")
	}
	if TokenEqual(goodToken, goodToken[:63]) ||
		TokenEqual(goodToken, "f"+goodToken[1:]) || TokenEqual("", "a") {
		t.Fatal("different tokens are equal")
	}
}

// TestTokenMissingNotDir is the regression test for issues #17 and
// #20: on Linux a token path through a regular file fails with ENOTDIR,
// which must count as missing, not damaged, on every platform.
func TestTokenMissingNotDir(t *testing.T) {
	notDir := &fs.PathError{Op: "open", Path: "file/sub/token",
		Err: syscall.ENOTDIR}
	for _, err := range []error{fs.ErrNotExist, notDir} {
		if !tokenMissing(err) {
			t.Errorf("%v must count as a missing token", err)
		}
	}
	if tokenMissing(errors.New("read error")) || tokenMissing(nil) {
		t.Error("other errors and nil must not count as missing")
	}
}

// TestLoadTokenMissingKeepsError checks that a missing token or an
// ENOTDIR parent still matches fs.ErrNotExist and keeps the path.
func TestLoadTokenMissingKeepsError(t *testing.T) {
	dir := t.TempDir()
	parent := filepath.Join(dir, "file")
	if err := os.WriteFile(parent, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(parent, "sub", "token")
	_, err := loadToken(path)
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("loadToken missing: %v, want fs.ErrNotExist", err)
	}
	if err == nil || !strings.Contains(err.Error(), path) {
		t.Fatalf("loadToken error %v loses the path %s", err, path)
	}
}

// TestTokenWriteFailKeepsRemoveError: when writing a new token fails
// and the half-written file cannot be removed, both errors are kept
// (issue #20 mutation).
func TestTokenWriteFailKeepsRemoveError(t *testing.T) {
	dir := t.TempDir()
	ro := filepath.Join(dir, "ro")
	if err := os.WriteFile(ro, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	oldOpen, oldRemove := openFile, removeFile
	t.Cleanup(func() { openFile, removeFile = oldOpen, oldRemove })
	// A read-only file makes the token write fail.
	openFile = func(string, int, fs.FileMode) (*os.File, error) {
		return os.Open(ro)
	}
	removeFile = func(string) error { return errors.New("remove broke") }
	_, err := LoadOrCreateToken(filepath.Join(dir, "token"))
	if err == nil || !strings.Contains(err.Error(), "remove broke") {
		t.Fatalf("remove error lost: %v", err)
	}
}
