// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// writeExec writes a stand-in program that can run. os.WriteFile keeps
// the mode of a file that already exists, so the mode is set here. On
// Linux a stand-in that cannot run is passed over, and the real tool
// further down the PATH runs instead (issues #17 and #20).
func writeExec(t *testing.T, path, body string) {
	t.Helper()
	writeLines(t, path, 0)
	if err := os.WriteFile(path, []byte(body), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o700); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "windows" {
		return
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm()&0o100 == 0 {
		t.Fatalf("stand-in %s cannot run: %v", path, err)
	}
}

// TC-134: heavy-mutate.sh is a heavy script, so it refuses to start on
// a developer PC outside GitHub Actions before it runs go or the tool.
func TestHeavyMutateRefusesDeveloperPC(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	called := filepath.Join(dir, "called")
	stub := "#!/usr/bin/env bash\n: > \"" + filepath.ToSlash(called) +
		"\"\n"
	for _, n := range []string{"go", "gremlins"} {
		writeExec(t, filepath.Join(bin, n), stub)
	}
	script := repoScript(t, "heavy-mutate.sh")
	path := "PATH=" + filepath.ToSlash(bin) + string(os.PathListSeparator) +
		os.Getenv("PATH")
	for _, ga := range []string{"GITHUB_ACTIONS=", "GITHUB_ACTIONS=false",
		"GITHUB_ACTIONS=TRUE"} {
		env := []string{ga, path, "MUT=./internal/gate",
			"RUNNER_TEMP=" + filepath.ToSlash(dir)}
		out, code := runShardScript(t, dir, script, env, "1", "1")
		if code != 2 || out != "" {
			t.Errorf("%s: got %q exit %d, want refusal exit 2",
				ga, out, code)
		}
	}
	if _, err := os.Stat(called); err == nil {
		t.Error("heavy-mutate.sh ran go or the tool on a developer PC")
	}
}

// TC-227: replay the mutation tool's own exclude rule on every plan.
// Gremlins v0.8.0 walks the package folder it is given and matches
// each pattern against the path inside that folder ("a.go"), so with
// the plans of shards 1 to 4 every top-level file is kept by exactly
// one shard. Patterns that named the folder ("pkg/a.go") matched
// nothing, so every shard mutated the whole package (issue #20).
func TestMutateShardPlansMatchToolPaths(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	files := map[string]int{"a.go": 40, "b.go": 30, "c.go": 20,
		"d.go": 10, "e.go": 5}
	shardPackage(t, dir, files)
	script := repoScript(t, "mutate-shard.sh")
	kept := map[string]int{}
	for s := 1; s <= 4; s++ {
		out, code := runShardScript(t, dir, script, nil,
			strconv.Itoa(s), "4", "./pkg")
		if code != 0 || out == "skip" {
			t.Fatalf("shard %d: got %q exit %d", s, out, code)
		}
		var rules []*regexp.Regexp
		for _, line := range strings.Split(out, "\n") {
			if !strings.HasPrefix(line, "--exclude-files=") {
				t.Fatalf("shard %d: bad flag %q", s, line)
			}
			rules = append(rules, regexp.MustCompile(
				strings.TrimPrefix(line, "--exclude-files=")))
		}
		for _, p := range toolPaths(t, filepath.Join(dir, "pkg")) {
			if !slices.ContainsFunc(rules, func(r *regexp.Regexp) bool {
				return r.MatchString(p)
			}) {
				kept[p]++
			}
		}
	}
	for name := range files {
		if kept[name] != 1 {
			t.Errorf("%s is kept by %d shards, want exactly 1",
				name, kept[name])
		}
	}
}

// toolPaths lists the non-test Go files the mutation tool walks in a
// package folder, as paths inside that folder.
func toolPaths(t *testing.T, pkg string) []string {
	t.Helper()
	var paths []string
	err := fs.WalkDir(os.DirFS(pkg), ".",
		func(p string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() && strings.HasSuffix(p, ".go") &&
				!strings.HasSuffix(p, "_test.go") {
				paths = append(paths, p)
			}
			return err
		})
	if err != nil {
		t.Fatal(err)
	}
	return paths
}

// TC-227: the mutation tool runs under a 6 GiB address-space cap, so a
// mutant that grows memory without end fails its own test instead of
// starving the runner and losing the job's logs (E-141, issue #20).
func TestHeavyMutateCapsMemory(t *testing.T) {
	t.Parallel()
	h := newHeavyRun(t, map[string]int{"a.go": 10, "b.go": 5})
	lim := filepath.ToSlash(filepath.Join(h.dir, "limit.txt"))
	writeExec(t, filepath.Join(h.dir, "runner", "bin", "gremlins"),
		"#!/usr/bin/env bash\nulimit -v > \""+lim+"\"\n")
	if out, code := h.run(t, "./pkg", "1", "1"); code != 0 {
		t.Fatalf("heavy-mutate 1 1: exit %d, output %q", code, out)
	}
	b, err := os.ReadFile(lim)
	if err != nil || strings.TrimSpace(string(b)) != "6291456" {
		t.Errorf("memory cap = %q %v, want 6291456", b, err)
	}
}

// TC-227: in a folder whose file list is far larger than a pipe
// buffer, one non-plain name still fails the plan closed.
func TestMutateShardRefusesBadNameInLongFolder(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	long := strings.Repeat("x", 60)
	for i := range 1500 {
		writeLines(t, filepath.Join(dir, "big",
			fmt.Sprintf("%s_%04d.go", long, i)), 1)
	}
	writeLines(t, filepath.Join(dir, "big", "a b.go"), 1)
	out, code := runShardScript(t, dir, repoScript(t, "mutate-shard.sh"),
		nil, "1", "4", "./big")
	if code != 64 || out != "" {
		t.Errorf("long folder with a bad name: got exit %d, %d bytes "+
			"of output, want exit 64 and none", code, len(out))
	}
}

// TC-227: only grep's clean answer (exit 1) passes the name check. A
// grep that fails (exit 2) or reports a bad name (exit 0) fails the
// plan closed, even though every name is plain; a clean pass still
// plans the shard: shard 1 of 2 keeps a.go and hides b.go.
func TestMutateShardRefusesGrepFailure(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	shardPackage(t, dir, map[string]int{"a.go": 10, "b.go": 5})
	script := repoScript(t, "mutate-shard.sh")
	for _, c := range []struct {
		code string
		want int
		out  string
	}{{"2", 64, ""}, {"0", 64, ""},
		{"1", 0, `--exclude-files=(^|/)b\.go$`}} {
		bin := filepath.Join(dir, "bin"+c.code)
		writeExec(t, filepath.Join(bin, "grep"),
			"#!/usr/bin/env bash\nexit "+c.code+"\n")
		path := "PATH=" + filepath.ToSlash(bin) +
			string(os.PathListSeparator) + os.Getenv("PATH")
		out, code := runShardScript(t, dir, script, []string{path},
			"1", "2", "./pkg")
		if code != c.want || out != c.out {
			t.Errorf("grep exit %s: got %q exit %d, want exit %d",
				c.code, out, code, c.want)
		}
	}
}
