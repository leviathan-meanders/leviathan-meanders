// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestFakeReadBatch(t *testing.T) {
	bin := buildFakeGit(t)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	for mode, wantErr := range map[string]bool{
		"good": false, "short": true,
		"notrailer": true, "exit": true,
	} {
		t.Setenv("FAKE_GIT_MODE", mode)
		idx := &Index{Entries: []Entry{{Path: "x"}}}
		err := readBatch(t.TempDir(), []string{"deadbeef"},
			[]int{0}, 1, idx)
		if (err != nil) != wantErr {
			t.Errorf("%s: got %v", mode, err)
		}
		if mode == "good" &&
			string(idx.Entries[0].Content) != "hello" {
			t.Errorf("bad body: %q", idx.Entries[0].Content)
		}
	}
}

func buildFakeGit(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	src := `package main
import ("fmt"; "io"; "os")
func main() {
  io.Copy(io.Discard, os.Stdin)
  switch os.Getenv("FAKE_GIT_MODE") {
  case "short":
    fmt.Print("deadbeef blob 10\nshort\n")
  case "notrailer":
    fmt.Print("deadbeef blob 5\nhello")
  case "exit":
    fmt.Print("deadbeef blob 5\nhello\n")
    os.Exit(1)
  case "badcheck":
    fmt.Print("deadbeef commit 5\n")
  case "badtree":
    fmt.Print("100644 blob deadbeef\n")
  case "badorder":
    fmt.Print("deadbeee blob 5\nhello\n")
  case "hugeblob":
    fmt.Print("deadbeef blob 60000000\n")
  case "bigbin":
    fmt.Print("deadbeef blob 6000000\n")
    buf := make([]byte, 6000000)
    for i := range buf { buf[i] = 'a' }
    os.Stdout.Write(buf)
    fmt.Print("\n")
  default:
    fmt.Print("deadbeef blob 5\nhello\n")
  }
}
`
	p := filepath.Join(dir, "main.go")
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	name := "git"
	if runtime.GOOS == "windows" {
		name = "git.exe"
	}
	out := filepath.Join(dir, name)
	cmd := exec.Command("go", "build", "-o", out, p)
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("fake git: %v: %s", err, b)
	}
	return dir
}

func TestCheckSecretsPatterns(t *testing.T) {
	cases := []string{
		"-----BEGIN RSA " + "PRIVATE KEY-----",
		"AK" + "IA" + strings.Repeat("A", 16),
		"AWS_SECRET" + "_ACCESS_KEY=x",
		"gh" + "p_" + strings.Repeat("a", 36),
		"github" + "_pat_" + strings.Repeat("a", 20),
		"gl" + "pat-" + strings.Repeat("a", 20),
		"xox" + "b-",
		"sk_" + "live_" + strings.Repeat("a", 24),
		"rk_" + "test_" + strings.Repeat("a", 24),
		"sk-" + "ant-" + strings.Repeat("a", 24),
		"AI" + "za" + strings.Repeat("a", 35),
		"ey" + "J" + strings.Repeat("a", 10) + "." +
			strings.Repeat("b", 10),
	}
	for _, s := range cases {
		r := &Report{}
		CheckSecrets(Entry{Path: "x.go",
			Content: []byte(s)}, r)
		if r.OK() {
			t.Errorf("%q should fail", s)
		}
	}
}

func TestVerifyPushBadCommit(t *testing.T) {
	dir, _ := attackRepo(t)
	zero := strings.Repeat("0", 40)
	input := "refs/heads/main deadbeef refs/heads/main " +
		zero + "\n"
	if err := VerifyPush(dir, strings.NewReader(input)); err == nil {
		t.Fatal("a bad commit must fail")
	}
}

func TestBlobHashBad(t *testing.T) {
	idx := &Index{SHAs: map[string]string{"x": "deadbeef"}}
	if _, err := blobHash(t.TempDir(), idx, "x"); err == nil {
		t.Fatal("a bad blob must fail")
	}
}

func TestLineAtOver(t *testing.T) {
	b := []byte("a\nb")
	if lineAt(b, len(b)+10) != 2 {
		t.Fatal("an oversized offset is wrong")
	}
}
