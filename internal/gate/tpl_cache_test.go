// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
)

var (
	tplBaseMu  sync.Mutex
	tplBaseDir string

	fixTplOnce sync.Once
	fixTplRepo string
	fixTplVlt  string
	fixTplErr  error

	atkTplOnce sync.Once
	atkTplRepo string
	atkTplVlt  string
	atkTplErr  error

	frzTplOnce sync.Once
	frzTplRem  string
	frzTplRepo string
	frzTplURL  string
	frzTplErr  error

	gitTplOnce sync.Once
	gitTplBin  string
	gitTplErr  error
)

func ensureTplBase() (string, error) {
	tplBaseMu.Lock()
	defer tplBaseMu.Unlock()
	if tplBaseDir != "" {
		return tplBaseDir, nil
	}
	dir, err := os.MkdirTemp("", "lm-gate-tpl-*")
	if err != nil {
		return "", err
	}
	tplBaseDir = dir
	return tplBaseDir, nil
}

func cleanupTemplates() {
	tplBaseMu.Lock()
	dir := tplBaseDir
	tplBaseDir = ""
	tplBaseMu.Unlock()
	if dir != "" {
		_ = os.RemoveAll(dir)
	}
}

func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry,
		werr error) error {
		if werr != nil {
			return werr
		}
		if d.Type()&(fs.ModeSymlink|fs.ModeIrregular) != 0 {
			return errors.New("refusing link in template")
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, info.Mode().Perm())
	})
}

func tplWrite(dir, rel, body string) error {
	p := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return os.WriteFile(p, []byte(body), 0o644)
}

func tplGitAll(dir string, cmds [][]string) error {
	for _, a := range cmds {
		if _, err := git(dir, a...); err != nil {
			return err
		}
	}
	return nil
}

func tplAddSkillsAndPins(dir, vault string) error {
	var b strings.Builder
	for _, n := range allSkills() {
		rel := skillFile(n)
		body := "# " + n + "\n"
		if err := tplWrite(dir, rel, body); err != nil {
			return err
		}
		sum := sha256.Sum256([]byte(body))
		b.WriteString(hex.EncodeToString(sum[:]))
		b.WriteString("  " + rel + "\n")
	}
	return tplWrite(vault, "policy/skill-pins.txt", b.String())
}

func fixtureTemplate(t *testing.T) (string, string) {
	t.Helper()
	fixTplOnce.Do(func() {
		fixTplRepo, fixTplVlt, fixTplErr = buildFixtureTemplate()
	})
	if fixTplErr != nil {
		t.Fatal(fixTplErr)
	}
	return fixTplRepo, fixTplVlt
}

func buildFixtureTemplate() (string, string, error) {
	base, err := ensureTplBase()
	if err != nil {
		return "", "", err
	}
	root := filepath.Join(base, "fixture")
	dir, vault := filepath.Join(root, "repo"), filepath.Join(root, "v")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", "", err
	}
	if err := tplWrite(vault, "policy/gate.key",
		strings.Repeat("k", 32)); err != nil {
		return "", "", err
	}
	if err := tplGitAll(dir, [][]string{
		{"init", "-q"}, {"config", "user.email", "t@example.com"},
		{"config", "user.name", "t"},
	}); err != nil {
		return "", "", err
	}
	spdx := "// SPDX-License-Identifier: Apache-2.0\n"
	sh := "#!/usr/bin/env bash\n" + spdx
	if err := writeFixtureRepoFiles(dir, vault, spdx, sh); err != nil {
		return "", "", err
	}
	return dir, vault, nil
}

func writeFixtureRepoFiles(dir, vault, spdx, sh string) error {
	for rel, body := range fixtureFiles(spdx, sh) {
		if err := tplWrite(dir, rel, body); err != nil {
			return err
		}
		if strings.HasPrefix(rel, ".githooks/") ||
			rel == "scripts/gate.sh" {
			p := filepath.Join(dir, filepath.FromSlash(rel))
			if err := os.Chmod(p, 0o755); err != nil {
				return err
			}
		}
	}
	if err := tplAddSkillsAndPins(dir, vault); err != nil {
		return err
	}
	if err := tplGitAll(dir, [][]string{
		{"add", "-A"},
		{"update-index", "--chmod=+x", ".githooks/pre-commit",
			".githooks/post-commit", ".githooks/pre-push",
			".githooks/commit-msg", "scripts/gate.sh"},
	}); err != nil {
		return err
	}
	idx, err := LoadIndex(dir)
	if err != nil {
		return err
	}
	var pins strings.Builder
	for _, p := range requiredFiles {
		pins.WriteString(idx.SHAs[p] + "  " + p + "\n")
	}
	if err := tplWrite(vault, "policy/gate-pins.txt",
		pins.String()); err != nil {
		return err
	}
	return tplWrite(vault, "policy/denylist.txt", "private.example\n")
}

func attackTemplate(t *testing.T) (string, string) {
	t.Helper()
	atkTplOnce.Do(func() {
		atkTplRepo, atkTplVlt, atkTplErr = buildAttackTemplate()
	})
	if atkTplErr != nil {
		t.Fatal(atkTplErr)
	}
	return atkTplRepo, atkTplVlt
}

func buildAttackTemplate() (string, string, error) {
	base, err := ensureTplBase()
	if err != nil {
		return "", "", err
	}
	root := filepath.Join(base, "attack")
	dir, vault := filepath.Join(root, "repo"), filepath.Join(root, "v")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", "", err
	}
	for _, w := range [][2]string{
		{"policy/gate.key", strings.Repeat("k", 32)},
		{"policy/denylist.txt", "private.example\n"},
	} {
		if err := tplWrite(vault, w[0], w[1]); err != nil {
			return "", "", err
		}
	}
	if err := tplGitAll(dir, [][]string{
		{"init", "-q"}, {"config", "user.email", "t@example.com"},
		{"config", "user.name", "t"},
		{"commit", "-q", "--allow-empty", "-m", "base"},
		{"update-ref", "refs/remotes/origin/main", "HEAD"},
		{"update-ref", "refs/heads/main", "HEAD"},
	}); err != nil {
		return "", "", err
	}
	head, err := git(dir, "rev-parse", "HEAD")
	if err != nil {
		return "", "", err
	}
	if err := tplWrite(vault, "policy/receipt-baseline.txt",
		strings.TrimSpace(head)); err != nil {
		return "", "", err
	}
	return dir, vault, tplAddSkillsAndPins(dir, vault)
}

func freezeTemplate(t *testing.T) (string, string, string) {
	t.Helper()
	frzTplOnce.Do(func() {
		frzTplRem, frzTplRepo, frzTplURL, frzTplErr =
			buildFreezeTemplate()
	})
	if frzTplErr != nil {
		t.Fatal(frzTplErr)
	}
	return frzTplRem, frzTplRepo, frzTplURL
}

func buildFreezeTemplate() (string, string, string, error) {
	base, err := ensureTplBase()
	if err != nil {
		return "", "", "", err
	}
	root := filepath.Join(base, "freeze")
	remote, dir := filepath.Join(root, "origin.git"),
		filepath.Join(root, "repo")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", "", "", err
	}
	if err := tplGitAll(root, [][]string{
		{"init", "--bare", "-q", remote},
	}); err != nil {
		return "", "", "", err
	}
	if err := tplWrite(dir, "base.txt", "x\n"); err != nil {
		return "", "", "", err
	}
	remURL := filepath.ToSlash(remote)
	if err := tplGitAll(dir, [][]string{
		{"init", "-q"}, {"symbolic-ref", "HEAD", "refs/heads/main"},
		{"config", "user.email", "t@example.invalid"},
		{"config", "user.name", "t"},
		{"config", "core.autocrlf", "false"}, {"add", "base.txt"},
		{"commit", "-q", "-m", "root"},
		{"remote", "add", "origin", remURL},
		{"push", "-q", "-u", "origin", "main"},
	}); err != nil {
		return "", "", "", err
	}
	err = tplGitAll(remote, [][]string{
		{"symbolic-ref", "HEAD", "refs/heads/main"},
	})
	return remote, dir, remURL, err
}

func fakeGitTemplate(t *testing.T) string {
	t.Helper()
	gitTplOnce.Do(func() {
		gitTplBin, gitTplErr = buildFakeGitTemplate()
	})
	if gitTplErr != nil {
		t.Fatal(gitTplErr)
	}
	return gitTplBin
}

func buildFakeGitTemplate() (string, error) {
	base, err := ensureTplBase()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, "fakegit")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	src := fakeGitSource()
	p := filepath.Join(dir, "main.go")
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		return "", err
	}
	name := "git"
	if runtime.GOOS == "windows" {
		name = "git.exe"
	}
	out := filepath.Join(dir, name)
	cmd := exec.Command("go", "build", "-o", out, p)
	if b, berr := cmd.CombinedOutput(); berr != nil {
		return "", errors.New(string(b))
	}
	return dir, nil
}

func TestCopyTreeAndTemplateCache(t *testing.T) {
	t.Parallel()
	src := t.TempDir()
	sub := filepath.Join(src, "sub")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	f := filepath.Join(sub, "run.sh")
	if err := os.WriteFile(f, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(t.TempDir(), "out")
	if err := copyTree(src, dst); err != nil {
		t.Fatalf("copyTree failed: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(dst, "sub", "run.sh"))
	if err != nil || string(got) != "#!/bin/sh\n" {
		t.Fatalf("copied content mismatch: %q err=%v", got, err)
	}
	if err := copyTree(filepath.Join(src, "missing"), dst); err == nil {
		t.Fatal("missing source must error")
	}
	fileDst := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(fileDst, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := copyTree(src, fileDst); err == nil {
		t.Fatal("file dst collision must error")
	}
	linkSrc, outside := t.TempDir(), t.TempDir()
	makeDirLink(t, filepath.Join(linkSrc, "ln"), outside)
	err = copyTree(linkSrc, filepath.Join(t.TempDir(), "out2"))
	if err == nil || !strings.Contains(err.Error(), "refusing link") {
		t.Fatalf("link in template must fail closed: %v", err)
	}
}

func TestTemplateCacheReuse(t *testing.T) {
	t.Parallel()
	r1, v1 := fixtureTemplate(t)
	r2, v2 := fixtureTemplate(t)
	if r1 == "" || r1 != r2 || v1 != v2 {
		t.Fatalf("fixtureTemplate mismatch: %q/%q vs %q/%q", r1, v1, r2, v2)
	}
	ar1, av1 := attackTemplate(t)
	ar2, av2 := attackTemplate(t)
	if ar1 == "" || ar1 != ar2 || av1 != av2 {
		t.Fatalf("attackTemplate mismatch: %q/%q vs %q/%q", ar1, av1, ar2, av2)
	}
	fm1, fd1, fu1 := freezeTemplate(t)
	fm2, fd2, fu2 := freezeTemplate(t)
	if fm1 == "" || fm1 != fm2 || fd1 != fd2 || fu1 != fu2 {
		t.Fatalf("freezeTemplate mismatch")
	}
	if g1, g2 := fakeGitTemplate(t), fakeGitTemplate(t); g1 == "" ||
		g1 != g2 {
		t.Fatalf("fakeGitTemplate mismatch: %q vs %q", g1, g2)
	}
}
