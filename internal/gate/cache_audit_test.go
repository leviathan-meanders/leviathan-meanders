// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestCacheWarnAt80Percent(t *testing.T) {
	t.Parallel()
	checkSize := func(n int) *Report {
		root := t.TempDir()
		writeAt(t, root, ".cache/data.bin", strings.Repeat("a", n))
		r := &Report{}
		checkCache(root, r, 10, maxCacheEntries)
		return r
	}
	if r := checkSize(8); !r.OK() || len(r.Warnings) != 0 {
		t.Fatalf("at 80%% want no warn/fail: %+v %+v",
			r.Warnings, r.Findings)
	}
	r9 := checkSize(9)
	if !r9.OK() || len(r9.Warnings) != 1 {
		t.Fatalf("at 90%% want 1 warn and OK: %+v %+v",
			r9.Warnings, r9.Findings)
	}
	var out bytes.Buffer
	r9.PrintWarnings(&out)
	if !strings.Contains(out.String(), "GATE WARN: ./.cache:") {
		t.Fatalf("unexpected PrintWarnings output: %q", out.String())
	}
	r9.Sensitive = func(p string) bool { return p == "./.cache" }
	out.Reset()
	r9.PrintWarnings(&out)
	if !strings.Contains(out.String(), "GATE WARN: {PATH}:") ||
		!strings.Contains(out.String(), "fix: redacted") {
		t.Fatalf("PrintWarnings must redact sensitive: %q",
			out.String())
	}
	if r := checkSize(10); !r.OK() || len(r.Warnings) != 1 ||
		len(r.Findings) != 0 {
		t.Fatalf("at 100%% cap want 1 warn, 0 fails: %+v %+v",
			r.Warnings, r.Findings)
	}
	if r := checkSize(11); r.OK() || len(r.Warnings) != 0 {
		t.Fatalf("over cap must fail without duplicate warn: %+v %+v",
			r.Findings, r.Warnings)
	}
}

func TestCachePruneLockSkipsPrune(t *testing.T) {
	t.Parallel()
	old := time.Now().Add(-8 * 24 * time.Hour)
	setup := func(lockAge time.Duration) (string, string, string) {
		root := t.TempDir()
		loose := writeAt(t, root, ".cache/old.bin", "x")
		unit := writeAt(t, root, ".cache/unit/a.bin", "y")
		lock := writeAt(t, root, ".cache/.prune.lock", "1")
		for _, p := range []string{loose, unit,
			filepath.Dir(unit)} {
			if err := os.Chtimes(p, old, old); err != nil {
				t.Fatal(err)
			}
		}
		lt := time.Now().Add(-lockAge)
		if err := os.Chtimes(lock, lt, lt); err != nil {
			t.Fatal(err)
		}
		return root, loose, unit
	}
	root1, loose1, unit1 := setup(30 * time.Minute)
	r1 := &Report{}
	CheckCache(root1, r1)
	if !r1.OK() {
		t.Fatalf("fresh lock check failed: %+v", r1.Findings)
	}
	if _, err := os.Stat(loose1); err != nil {
		t.Error("fresh lock must preserve old loose file")
	}
	if _, err := os.Stat(unit1); err != nil {
		t.Error("fresh lock must preserve old unit")
	}
	root2, loose2, unit2 := setup(3 * time.Hour)
	r2 := &Report{}
	CheckCache(root2, r2)
	if !r2.OK() {
		t.Fatalf("stale lock check failed: %+v", r2.Findings)
	}
	if _, err := os.Stat(loose2); !os.IsNotExist(err) {
		t.Error("stale lock must allow pruning loose file")
	}
	if _, err := os.Stat(filepath.Dir(unit2)); !os.IsNotExist(err) {
		t.Error("stale lock must allow pruning old unit")
	}
}

func TestCacheWholeUnitPrune(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	old := time.Now().Add(-8 * 24 * time.Hour)
	mixedOld := writeAt(t, root, ".cache/unit-mixed/old.bin", "1")
	mixedNew := writeAt(t, root, ".cache/unit-mixed/new.bin", "2")
	allOldA := writeAt(t, root, ".cache/unit-all-old/a.bin", "3")
	allOldB := writeAt(t, root, ".cache/unit-all-old/sub/b.bin", "4")
	roOld := writeAt(t, root, ".cache/unit-ro/old.bin", "5")
	for _, p := range []string{
		mixedOld, filepath.Dir(mixedOld),
		allOldA, allOldB, filepath.Dir(allOldB),
		filepath.Dir(allOldA), roOld, filepath.Dir(roOld),
	} {
		if err := os.Chtimes(p, old, old); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Chmod(roOld, 0o400); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(roOld, 0o600) })
	r := &Report{}
	CheckCache(root, r)
	if !r.OK() {
		t.Fatalf("whole unit prune failed: %+v", r.Findings)
	}
	if _, err := os.Stat(mixedOld); err != nil {
		t.Error("mixed unit must keep old file")
	}
	if _, err := os.Stat(mixedNew); err != nil {
		t.Error("mixed unit must keep new file")
	}
	if _, err := os.Stat(roOld); err != nil {
		t.Error("read-only unit must keep old file")
	}
	if _, err := os.Stat(filepath.Dir(allOldA)); !os.IsNotExist(err) {
		t.Error("all-old unit folder must be removed")
	}
}

func TestCacheCountsBuckOutAndNodeModules(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeAt(t, root, "buck-out/obj.bin", "123456")
	pkg := writeAt(t, root, "ui/node_modules/pkg/index.js", "12345")
	nm := filepath.Join(root, "ui", "node_modules")
	if runtime.GOOS == "windows" {
		junc := filepath.Join(nm, "junc")
		if err := exec.Command("cmd", "/c", "mklink", "/J", junc,
			filepath.Dir(pkg)).Run(); err != nil {
			t.Fatalf("mklink /J failed: %v", err)
		}
	} else {
		if err := os.Symlink(filepath.Dir(pkg),
			filepath.Join(nm, "link")); err != nil {
			t.Fatal(err)
		}
	}
	r := &Report{}
	checkCache(root, r, 10, maxCacheEntries)
	if r.OK() {
		t.Fatal("buck-out + ui/node_modules over 10 bytes must fail")
	}
	for _, f := range r.Findings {
		if strings.Contains(f.Rule, "link") {
			t.Fatalf("sibling symlinks must not fail: %+v", f)
		}
	}
}

func TestCheckCacheOutputsTrackedAndStray(t *testing.T) {
	t.Parallel()
	badPaths := []string{
		".cache2/x", "target/x", "buck-out/a", "ui/node_modules/a",
		".gocache/x", "cache/x", "dist/x",
		"engine_rust/target/a", "ui/dist/a",
	}
	for _, p := range badPaths {
		idx := &Index{Paths: map[string]bool{p: true}}
		r := &Report{}
		CheckCacheOutputs(t.TempDir(), idx, r)
		if r.OK() {
			t.Errorf("tracked path %q must fail", p)
		}
	}
	strays := []string{
		"target", "dist", "engine_rust/target", "ui/dist",
		".cache2", "cache", ".gocache", ".cargo-cache",
		".buck-cache", ".pnpm-store",
	}
	for _, stray := range strays {
		root := t.TempDir()
		p := filepath.Join(root, filepath.FromSlash(stray))
		if err := os.MkdirAll(p, 0o755); err != nil {
			t.Fatal(err)
		}
		r := &Report{}
		CheckCacheOutputs(root, &Index{}, r)
		if r.OK() {
			t.Errorf("worktree %q must fail", stray)
		}
	}
	clean := t.TempDir()
	writeAt(t, clean, ".cache/ok.bin", "x")
	writeAt(t, clean, "buck-out/ok.bin", "x")
	writeAt(t, clean, "ui/node_modules/ok.js", "x")
	r := &Report{}
	CheckCacheOutputs(clean, &Index{
		Paths: map[string]bool{"internal/gate/cache.go": true},
	}, r)
	if !r.OK() {
		t.Fatalf("clean repo with ADR-0003 siblings failed: %+v",
			r.Findings)
	}
}

// TestCacheAuditNoHomeWrites uses t.Setenv, which cannot combine with
// t.Parallel in Go's testing package.
func TestCacheAuditNoHomeWrites(t *testing.T) {
	sentinel := t.TempDir()
	t.Setenv("HOME", sentinel)
	t.Setenv("USERPROFILE", sentinel)
	t.Setenv("LOCALAPPDATA", sentinel)
	root := t.TempDir()
	r := &Report{}
	CheckCache(root, r)
	CheckCacheOutputs(root, &Index{}, r)
	if !r.OK() {
		t.Fatalf("clean check failed: %+v", r.Findings)
	}
	entries, err := os.ReadDir(sentinel)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("expected 0 writes to sentinel home, got %d",
			len(entries))
	}
	st, err := os.Stat(filepath.Join(root, ".cache"))
	if err != nil || !st.IsDir() {
		t.Fatalf("expected .cache dir under root: %v", err)
	}
}

func TestCacheWindowsCaseInsensitiveGoAndTmp(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	old := time.Now().Add(-8 * 24 * time.Hour)
	goBuildOld := writeAt(t, root, ".cache/GO-BUILD/old.bin", "1")
	goModOld := writeAt(t, root, ".cache/Go-Mod/old.bin", "2")
	tmpOld := writeAt(t, root, ".cache/TMP/old.bin", "3")
	tmpNew := writeAt(t, root, ".cache/TMP/new.bin", "4")
	for _, p := range []string{
		goBuildOld, filepath.Dir(goBuildOld),
		goModOld, filepath.Dir(goModOld),
		tmpOld, filepath.Dir(tmpOld),
	} {
		if err := os.Chtimes(p, old, old); err != nil {
			t.Fatal(err)
		}
	}
	r := &Report{}
	CheckCache(root, r)
	if !r.OK() {
		t.Fatalf("CheckCache failed: %+v", r.Findings)
	}
	if _, err := os.Stat(tmpNew); err != nil {
		t.Errorf("must preserve %s: %v", tmpNew, err)
	}
	if runtime.GOOS == "windows" {
		if _, err := os.Stat(tmpOld); !os.IsNotExist(err) {
			t.Errorf("Windows TMP/old must be pruned: err=%v", err)
		}
		for _, p := range []string{goBuildOld, goModOld} {
			if _, err := os.Stat(p); err != nil {
				t.Errorf("Windows must preserve %s: %v", p, err)
			}
		}
		return
	}
	if _, err := os.Stat(tmpOld); err != nil {
		t.Errorf("Linux mixed unit TMP must keep old: %v", err)
	}
	for _, p := range []string{goBuildOld, goModOld} {
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Errorf("Linux unit %s must be pruned: err=%v", p, err)
		}
	}
}
