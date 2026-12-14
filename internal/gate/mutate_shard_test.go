// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// runShardScript runs one Bash script in dir with extra environment,
// timing out after a minute. It returns the trimmed output and exit.
func runShardScript(t *testing.T, dir, script string, env []string,
	args ...string) (string, int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, gitBash(t),
		append([]string{filepath.ToSlash(script)}, args...)...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	cmd.WaitDelay = waitDelay
	out, err := cmd.Output()
	if ctx.Err() != nil {
		t.Fatalf("%s %q timed out: %v", script, args, ctx.Err())
	}
	text := strings.TrimSpace(string(out))
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		// Shown when the test fails, so a CI-only failure says why.
		t.Logf("%s %q stderr: %s", filepath.Base(script), args,
			exit.Stderr)
		return text, exit.ExitCode()
	}
	if err != nil {
		t.Fatalf("%s %q: %v", script, args, err)
	}
	return text, 0
}

// repoScript is the absolute path of one script in scripts/.
func repoScript(t *testing.T, name string) string {
	t.Helper()
	p, err := filepath.Abs(filepath.Join("..", "..", "scripts", name))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// writeLines writes a file of n lines, making its folder first.
func writeLines(t *testing.T, path string, n int) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	body := strings.Repeat("// line\n", n)
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

// shardPackage writes pkg/ in dir with the given non-test files and
// line counts, plus a test file and a subfolder file to be ignored.
func shardPackage(t *testing.T, dir string, files map[string]int) {
	t.Helper()
	for name, n := range files {
		writeLines(t, filepath.Join(dir, "pkg", name), n)
	}
	writeLines(t, filepath.Join(dir, "pkg", "big_test.go"), 900)
	writeLines(t, filepath.Join(dir, "pkg", "sub", "deep.go"), 800)
}

// excludedFiles parses mutate-shard.sh output into the file names it
// hides, checking each flag's shape and that every dot is escaped.
func excludedFiles(t *testing.T, out string) []string {
	t.Helper()
	const pre, suf = "--exclude-files=(^|/)pkg/", "$"
	var names []string
	for _, line := range strings.Split(out, "\n") {
		if line == "" {
			continue
		}
		if !strings.HasPrefix(line, pre) || !strings.HasSuffix(line, suf) {
			t.Fatalf("bad exclude flag %q", line)
		}
		raw := strings.TrimSuffix(strings.TrimPrefix(line, pre), suf)
		if strings.Count(raw, ".") != strings.Count(raw, `\.`) {
			t.Errorf("unescaped dot in %q", line)
		}
		names = append(names, strings.ReplaceAll(raw, `\.`, "."))
	}
	return names
}

// TC-227, E-140: every non-test top-level file is kept by exactly one
// of 4 shards, and the shards' line totals differ by at most the
// longest file.
func TestMutateShardSplitsEveryFileOnce(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	files := map[string]int{"a.go": 120, "b.go": 7, "c.go": 300,
		"d.go": 45, "e.go": 45, "f.go": 210, "g.go": 1, "h.go": 88,
		"i.go": 150}
	shardPackage(t, dir, files)
	script := repoScript(t, "mutate-shard.sh")
	owner := map[string]int{}
	var totals []int
	for s := 1; s <= 4; s++ {
		out, code := runShardScript(t, dir, script, nil,
			strconv.Itoa(s), "4", "./pkg")
		if code != 0 || out == "skip" {
			t.Fatalf("shard %d: got %q exit %d", s, out, code)
		}
		hidden := excludedFiles(t, out)
		total := 0
		for name, n := range files {
			if slices.Contains(hidden, name) {
				continue
			}
			if prev, ok := owner[name]; ok {
				t.Errorf("%s kept by shards %d and %d", name, prev, s)
			}
			owner[name] = s
			total += n
		}
		for _, h := range hidden {
			if _, ok := files[h]; !ok {
				t.Errorf("shard %d hides unknown file %q", s, h)
			}
		}
		totals = append(totals, total)
	}
	if len(owner) != len(files) {
		t.Errorf("kept %d of %d files: %v", len(owner), len(files), owner)
	}
	if spread := slices.Max(totals) - slices.Min(totals); spread > 300 {
		t.Errorf("line totals %v differ by %d, past 300", totals, spread)
	}
}

// TC-227: a shard past the file count owns nothing and prints only
// "skip", so its job mutates nothing rather than everything.
func TestMutateShardSkipsWhenNoFileLeft(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	shardPackage(t, dir, map[string]int{"a.go": 10, "b.go": 20})
	out, code := runShardScript(t, dir, repoScript(t, "mutate-shard.sh"),
		nil, "3", "3", "./pkg")
	if code != 0 || out != "skip" {
		t.Fatalf("shard 3 of 3 over 2 files: got %q exit %d", out, code)
	}
}

// TC-227: each bad shard, count, or package is refused with exit 64
// and no output.
func TestMutateShardRefusesBadValues(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	shardPackage(t, dir, map[string]int{"a.go": 10})
	for _, p := range []string{"empty/only_test.go", "empty/README.md",
		"odd/a+b.go", "spaced/a b.go", "spaced/c.go"} {
		writeLines(t, filepath.Join(dir, p), 5)
	}
	script := repoScript(t, "mutate-shard.sh")
	cases := [][]string{
		{"0", "4", "./pkg"}, {"00", "4", "./pkg"}, {"x", "4", "./pkg"},
		{"100", "4", "./pkg"}, {"5", "4", "./pkg"}, {"1", "0", "./pkg"},
		{"1", "4", "../x"}, {"1", "4", "/abs"}, {"1", "4", "./nope"},
		{"1", "4", "./empty"}, {"", "4", "./pkg"}, {"1", "4", ""},
		{"1", "4", "./odd"}, {"1", "4", "./spaced"}, {"1", "4", "./a b"},
		{"1", "4", "./p;x"}, {"1", "1x", "./pkg"}, {"1", "4", "."},
	}
	for _, args := range cases {
		out, code := runShardScript(t, dir, script, nil, args...)
		if code != 64 || out != "" {
			t.Errorf("mutate-shard %q: got %q exit %d, want 64",
				args, out, code)
		}
	}
	// The edges pass: 1 of 1 hides nothing; 99 of 99 owns nothing.
	if out, code := runShardScript(t, dir, script, nil, "1", "1",
		"./pkg"); code != 0 || out != "" {
		t.Errorf("1 1: got %q exit %d, want no flag", out, code)
	}
	if out, code := runShardScript(t, dir, script, nil, "99", "99",
		"./pkg"); code != 0 || out != "skip" {
		t.Errorf("99 99: got %q exit %d, want skip", out, code)
	}
}

// heavyRun is a temp copy of the repo layout for heavy-mutate.sh, with
// a stand-in go on the PATH and a stand-in Gremlins that log calls.
type heavyRun struct {
	dir, goLog, gremLog string
	env                 []string
}

// newHeavyRun copies the three scripts, writes the stand-ins, and
// writes pkg/ with the given files.
func newHeavyRun(t *testing.T, files map[string]int) heavyRun {
	t.Helper()
	dir := t.TempDir()
	for _, s := range []string{"heavy-mutate.sh", "mutate-shard.sh",
		"cpu-plan.sh"} {
		b, err := os.ReadFile(repoScript(t, s))
		if err != nil {
			t.Fatal(err)
		}
		writeLines(t, filepath.Join(dir, "scripts", s), 0)
		err = os.WriteFile(filepath.Join(dir, "scripts", s), b, 0o700)
		if err != nil {
			t.Fatal(err)
		}
	}
	shardPackage(t, dir, files)
	h := heavyRun{dir: dir, goLog: filepath.Join(dir, "go.log"),
		gremLog: filepath.Join(dir, "gremlins.log")}
	fakeBin := filepath.Join(dir, "fakebin")
	runner := filepath.Join(dir, "runner")
	stub := map[string]string{
		filepath.Join(fakeBin, "go"): "#!/usr/bin/env bash\n" +
			"echo \"$*\" >> \"$GOLOG\"\nexit 0\n",
		filepath.Join(runner, "bin", "gremlins"): "#!/usr/bin/env bash\n" +
			"echo CALL >> \"$GREMLOG\"\n" +
			"printf '%s\\n' \"$@\" >> \"$GREMLOG\"\n" +
			// Like the real tool, it writes its report and fails when
			// the report folder is missing.
			"while [ $# -gt 0 ]; do\n" +
			"  if [ \"$1\" = --output ]; then : > \"$2\" || exit 1; fi\n" +
			"  shift\ndone\n",
	}
	for p, body := range stub {
		writeExec(t, p, body)
	}
	h.env = []string{
		"PATH=" + fakeBin + string(os.PathListSeparator) +
			os.Getenv("PATH"),
		"RUNNER_TEMP=" + filepath.ToSlash(runner), "GITHUB_ACTIONS=true",
		"GOLOG=" + filepath.ToSlash(h.goLog),
		"GREMLOG=" + filepath.ToSlash(h.gremLog),
	}
	return h
}

// run starts heavy-mutate.sh with MUT and the shard arguments.
func (h heavyRun) run(t *testing.T, mut string, args ...string) (
	string, int) {
	t.Helper()
	env := append(slices.Clone(h.env), "MUT="+mut)
	return runShardScript(t, h.dir,
		filepath.Join(h.dir, "scripts", "heavy-mutate.sh"), env, args...)
}

// gremlinsArgs reads the stand-in Gremlins log: one slice per call.
func (h heavyRun) gremlinsArgs(t *testing.T) [][]string {
	t.Helper()
	b, err := os.ReadFile(h.gremLog)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	var calls [][]string
	for _, line := range strings.Split(strings.TrimSpace(string(b)),
		"\n") {
		line = strings.TrimRight(line, "\r")
		if line == "CALL" {
			calls = append(calls, nil)
		} else if len(calls) > 0 {
			calls[len(calls)-1] = append(calls[len(calls)-1], line)
		}
	}
	return calls
}

// hasPair reports whether flag is followed by want in args.
func hasPair(args []string, flag, want string) bool {
	i := slices.Index(args, flag)
	return i >= 0 && i+1 < len(args) && args[i+1] == want
}

// TC-227: a good shard installs the tool once and mutates its own
// share, hiding the other shards' files and naming its report.
func TestHeavyMutateRunsOneShard(t *testing.T) {
	t.Parallel()
	files := map[string]int{"a.go": 120, "b.go": 7, "c.go": 300,
		"d.go": 45, "e.go": 210}
	h := newHeavyRun(t, files)
	out, code := h.run(t, "./pkg", "2", "4")
	if code != 0 {
		t.Fatalf("heavy-mutate 2 4: exit %d, output %q", code, out)
	}
	if b, err := os.ReadFile(h.goLog); err != nil ||
		!strings.Contains(string(b), "install") {
		t.Errorf("go install was not run: %q %v", b, err)
	}
	plan, pc := runShardScript(t, h.dir, repoScript(t, "mutate-shard.sh"),
		nil, "2", "4", "./pkg")
	if pc != 0 || plan == "skip" || plan == "" {
		t.Fatalf("plan for shard 2: %q exit %d", plan, pc)
	}
	calls := h.gremlinsArgs(t)
	if len(calls) != 1 {
		t.Fatalf("gremlins calls: %q, want one", calls)
	}
	args := calls[0]
	if len(args) < 2 || args[0] != "unleash" || args[1] != "./pkg" {
		t.Errorf("gremlins did not start with unleash ./pkg: %q", args)
	}
	for _, ex := range strings.Split(plan, "\n") {
		if !slices.Contains(args, ex) {
			t.Errorf("missing exclude flag %q in %q", ex, args)
		}
	}
	if !hasPair(args, "--output", ".cache/gremlins-2-1-pkg.json") ||
		!hasPair(args, "--threshold-efficacy", "95") ||
		!hasPair(args, "--threshold-mcover", "95") ||
		!hasPair(args, "--test-cpu", "2") ||
		!slices.Contains(args, "--workers") {
		t.Errorf("gremlins flags wrong: %q", args)
	}
	// The fresh runner had no .cache/ folder; the run made it.
	if _, err := os.Stat(filepath.Join(h.dir, ".cache",
		"gremlins-2-1-pkg.json")); err != nil {
		t.Errorf("the report was not written: %v", err)
	}
}

// TC-227: an empty package list, a shard that owns no file, and a bad
// shard never run the tool; only the bad shard fails.
func TestHeavyMutateRunsNothingWhenItShouldNot(t *testing.T) {
	t.Parallel()
	h := newHeavyRun(t, map[string]int{"a.go": 10, "b.go": 20})
	out, code := h.run(t, "", "1", "4")
	if code != 0 || !strings.Contains(out, "No Go package to mutate") {
		t.Errorf("empty MUT: got %q exit %d", out, code)
	}
	if out, code = h.run(t, "./pkg", "3", "3"); code != 0 {
		t.Errorf("shard owning no file: got %q exit %d", out, code)
	}
	if out, code = h.run(t, "./pkg", "x", "4"); code == 0 {
		t.Errorf("bad shard x passed: %q", out)
	}
	if calls := h.gremlinsArgs(t); len(calls) != 0 {
		t.Errorf("gremlins ran: %q", calls)
	}
}

// TC-227: one shard of one passes no exclude flag, and two packages
// get one run each, with reports named after their place.
func TestHeavyMutateOneShardTwoPackages(t *testing.T) {
	t.Parallel()
	h := newHeavyRun(t, map[string]int{"a.go": 10, "b.go": 20})
	writeLines(t, filepath.Join(h.dir, "pkg2", "c.go"), 15)
	out, code := h.run(t, "./pkg ./pkg2", "1", "1")
	if code != 0 {
		t.Fatalf("heavy-mutate 1 1: exit %d, output %q", code, out)
	}
	calls := h.gremlinsArgs(t)
	if len(calls) != 2 {
		t.Fatalf("gremlins calls: %q, want two", calls)
	}
	for i, want := range []string{".cache/gremlins-1-1-pkg.json",
		".cache/gremlins-1-2-pkg2.json"} {
		if !hasPair(calls[i], "--output", want) {
			t.Errorf("call %d: no --output %s in %q", i, want, calls[i])
		}
		for _, a := range calls[i] {
			if strings.HasPrefix(a, "--exclude-files") {
				t.Errorf("call %d hides a file: %q", i, a)
			}
		}
	}
}

// TC-227: a shard with no file of one package still mutates the next.
func TestHeavyMutateSkipsOnlyEmptyShare(t *testing.T) {
	t.Parallel()
	h := newHeavyRun(t, map[string]int{"a.go": 10})
	for _, n := range []string{"c", "d", "e"} {
		writeLines(t, filepath.Join(h.dir, "pkg2", n+".go"), 15)
	}
	out, code := h.run(t, "./pkg ./pkg2", "3", "3")
	if code != 0 {
		t.Fatalf("heavy-mutate 3 3: exit %d, output %q", code, out)
	}
	calls := h.gremlinsArgs(t)
	if len(calls) != 1 || len(calls[0]) < 2 || calls[0][1] != "./pkg2" ||
		!hasPair(calls[0], "--output", ".cache/gremlins-3-2-pkg2.json") {
		t.Errorf("gremlins calls: %q, want one run of ./pkg2", calls)
	}
}
