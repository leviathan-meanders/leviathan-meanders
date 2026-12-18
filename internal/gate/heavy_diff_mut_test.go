// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// diffRepo builds a two-commit SHA-256 Git repository where base is an
// ancestor of HEAD (ver.txt is "base" in base and "head" in HEAD) and
// a stand-in go binary whose body is goBody.
func diffRepo(t *testing.T, goBody string) (string, string, string) {
	t.Helper()
	dir := t.TempDir()
	runGit(t, dir, "init", "-q", "--object-format=sha256")
	runGit(t, dir, "config", "user.email", "t@example.com")
	runGit(t, dir, "config", "user.name", "t")
	writeAt(t, dir, "ver.txt", "base\n")
	runGit(t, dir, "add", "ver.txt")
	runGit(t, dir, "commit", "-q", "-m", "base")
	base := strings.TrimSpace(gitOrFail(t, dir, "rev-parse", "HEAD"))
	writeAt(t, dir, "ver.txt", "head\n")
	runGit(t, dir, "add", "ver.txt")
	runGit(t, dir, "commit", "-q", "-m", "head")
	fb := filepath.Join(t.TempDir(), "fakego")
	writeExec(t, filepath.Join(fb, "go"), "#!/bin/bash\n"+goBody)
	pathEnv := "PATH=" + fb + string(os.PathListSeparator) +
		os.Getenv("PATH")
	return dir, base, pathEnv
}

// runDiff executes scripts/heavy-diff.sh against an ancestor base using
// a stand-in go binary and returns the repo dir, output, and exit code.
func runDiff(t *testing.T, goBody string) (string, string, int) {
	t.Helper()
	dir, base, pathEnv := diffRepo(t, goBody)
	_, out, code := runHeavyScriptIn(t, dir, "heavy-diff.sh", "unused",
		nil, "GITHUB_ACTIONS=true", "RUNNER_TEMP=", "BASE_READ=ok",
		"BASE="+base, pathEnv)
	return dir, out, code
}

// TC-254, REQ-00-153: heavy-diff.sh passes cleanly when HEAD keeps all
// base passes, fails and reports any regressed test in diff-report.txt,
// and fails closed when base or head records zero passing tests.
func TestHeavyDiffAncestorRuns(t *testing.T) {
	t.Parallel()
	passKeep := `printf '{"Action":"pass","Package":"example.test/p",` +
		`"Test":"TestKeep"}\n'` + "\n"
	passReg := `printf '{"Action":"pass","Package":"example.test/p",` +
		`"Test":"TestReg"}\n'` + "\n"
	failReg := `printf '{"Action":"fail","Package":"example.test/p",` +
		`"Test":"TestReg"}\n'` + "\n"

	dir, out, code := runDiff(t, passKeep+passReg+"exit 0\n")
	if code != 0 {
		t.Fatalf("clean diff: got %d, want 0: %s", code, out)
	}
	rep, err := os.ReadFile(filepath.Join(dir, ".cache",
		"diff-report.txt"))
	if err != nil {
		t.Fatalf("read clean diff-report.txt: %v", err)
	}
	if strings.TrimSpace(string(rep)) != "" {
		t.Errorf("clean diff-report.txt must be empty, got %q", rep)
	}

	regBody := "v=$(cat ver.txt)\n" + passKeep +
		"if [ \"$v\" = \"base\" ]; then\n" + passReg + "exit 0\nfi\n" +
		failReg + "exit 1\n"
	dir, out, code = runDiff(t, regBody)
	if code != 1 ||
		!strings.Contains(out, "HEAVY FAIL: regressed test "+
			"example.test/p TestReg") {
		t.Fatalf("regressed diff: got %d: %s", code, out)
	}
	rep, err = os.ReadFile(filepath.Join(dir, ".cache",
		"diff-report.txt"))
	if err != nil {
		t.Fatalf("read regressed diff-report.txt: %v", err)
	}
	if strings.TrimSpace(string(rep)) != "example.test/p TestReg" {
		t.Errorf("diff-report.txt: got %q", string(rep))
	}
}

// TC-254, REQ-00-153: extract_pass scans past escaped quotes and
// backslashes inside JSON strings so a subtest name like TestQuote/a\"b
// is preserved intact instead of truncated at \".
func TestHeavyDiffEscapedQuoteTestName(t *testing.T) {
	t.Parallel()
	passQ1 := `printf '%s\n' '{"Action":"pass","Package":"example.test/p",` +
		`"Test":"TestQuote/a\"b"}'` + "\n"
	passQ2 := `printf '%s\n' '{"Action":"pass","Package":"example.test/p",` +
		`"Test":"TestQuote/a\"c"}'` + "\n"
	passSl := `printf '%s\n' '{"Action":"pass","Package":"example.test/p",` +
		`"Test":"TestSlash/a\\"}'` + "\n"
	failQ1 := `printf '%s\n' '{"Action":"fail","Package":"example.test/p",` +
		`"Test":"TestQuote/a\"b"}'` + "\n"

	body := "v=$(cat ver.txt)\n" + passQ2 + passSl +
		"if [ \"$v\" = \"base\" ]; then\n" + passQ1 + "exit 0\nfi\n" +
		failQ1 + "exit 1\n"
	dir, out, code := runDiff(t, body)
	want := `example.test/p TestQuote/a\"b`
	if code != 1 || !strings.Contains(out,
		"HEAVY FAIL: regressed test "+want) {
		t.Fatalf("escaped quote diff: got %d: %s", code, out)
	}
	rep, err := os.ReadFile(filepath.Join(dir, ".cache",
		"diff-report.txt"))
	if err != nil {
		t.Fatalf("read diff-report.txt: %v", err)
	}
	if strings.TrimSpace(string(rep)) != want {
		t.Errorf("diff-report.txt: got %q, want %q", string(rep), want)
	}
}

// TC-254, REQ-00-153: heavy-diff.sh fails closed with stderr details
// when base passes nothing or when head records zero passes (even on
// exit 0).
func TestHeavyDiffZeroPassFailsClosed(t *testing.T) {
	t.Parallel()
	passKeep := `printf '{"Action":"pass","Package":"example.test/p",` +
		`"Test":"TestKeep"}\n'` + "\n"

	baseFail := "v=$(cat ver.txt)\n" +
		"if [ \"$v\" = \"base\" ]; then\n" +
		"  echo 'base broke' >&2\n  exit 1\nfi\n" +
		passKeep + "exit 0\n"
	_, out, code := runDiff(t, baseFail)
	if code != 1 || !strings.Contains(out, "HEAVY FAIL") ||
		!strings.Contains(out, "diff-base.err") ||
		!strings.Contains(out, "base broke") {
		t.Fatalf("zero-pass base: got %d: %s", code, out)
	}

	headFail := "v=$(cat ver.txt)\n" +
		"if [ \"$v\" = \"base\" ]; then\n" +
		passKeep + "exit 0\nfi\n" +
		"echo 'head broke' >&2\nexit 1\n"
	_, out, code = runDiff(t, headFail)
	if code != 1 || !strings.Contains(out, "HEAVY FAIL") ||
		!strings.Contains(out, "diff-head.err") ||
		!strings.Contains(out, "head broke") {
		t.Fatalf("zero-pass head: got %d: %s", code, out)
	}

	headEmptyZero := "v=$(cat ver.txt)\n" +
		"if [ \"$v\" = \"base\" ]; then\n" +
		passKeep + "exit 0\nfi\n" +
		"exit 0\n"
	_, out, code = runDiff(t, headEmptyZero)
	if code != 1 || !strings.Contains(out, "HEAVY FAIL") ||
		!strings.Contains(out, "diff-head.err") ||
		!strings.Contains(out, "exit 0") {
		t.Fatalf("zero-pass head exit 0: got %d: %s", code, out)
	}
}

// TC-254, REQ-00-153: surviving mutants fail below 95% with survivor
// output and JSON report; a shard assigned zero mutants exits 0.
func TestHookMutSurvivorsAndEmptyShard(t *testing.T) {
	t.Parallel()
	dir, pathEnv := writeHookMutRepo(t, "exit 0\n")
	_, out, code := runHeavyScriptIn(t, dir, "heavy-hookmut.sh",
		"unused", []string{"1", "1"}, "GITHUB_ACTIONS=true",
		"RUNNER_TEMP="+dir, pathEnv)
	if code != 1 ||
		!strings.Contains(out, "scripts/m.sh:2 -eq<->-ne") ||
		!strings.Contains(out, "scripts/m.sh:3 -eq<->-ne") ||
		!strings.Contains(out, "hook mutation score 0/2 is below 95%") {
		t.Fatalf("survivors: got %d: %s", code, out)
	}
	raw, err := os.ReadFile(filepath.Join(dir, ".cache",
		"hookmut-1.json"))
	if err != nil {
		t.Fatalf("read hookmut-1.json: %v", err)
	}
	js := string(raw)
	for _, want := range []string{
		`"shard":1,"killed":0,"survived":2`,
		`"scripts/m.sh:2 -eq<->-ne"`,
		`"scripts/m.sh:3 -eq<->-ne"`,
	} {
		if !strings.Contains(js, want) {
			t.Errorf("hookmut-1.json lacks %s: %s", want, js)
		}
	}
	restored, err := os.ReadFile(filepath.Join(dir, "scripts", "m.sh"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(restored), "-ne") {
		t.Errorf("scripts/m.sh was not restored: %s", restored)
	}

	dir, pathEnv = writeHookMutRepo(t, "exit 1\n")
	_, out, code = runHeavyScriptIn(t, dir, "heavy-hookmut.sh",
		"unused", []string{"3", "4"}, "GITHUB_ACTIONS=true",
		"RUNNER_TEMP="+dir, pathEnv)
	if code != 0 {
		t.Fatalf("TOTAL=0 shard: got %d: %s", code, out)
	}
	raw, err = os.ReadFile(filepath.Join(dir, ".cache",
		"hookmut-3.json"))
	if err != nil {
		t.Fatalf("read hookmut-3.json: %v", err)
	}
	if !strings.Contains(string(raw),
		`"shard":3,"killed":0,"survived":0,"survivors":[]`) {
		t.Errorf("empty shard JSON: %s", raw)
	}
}

// TC-254, REQ-00-153: invalid SHARD/COUNT arguments exit 2, and a map
// entry with a missing script or missing test regex exits 1.
func TestHookMutBadArgsAndMapErrors(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	for _, args := range [][]string{
		nil, {"0", "4"}, {"5", "4"}, {"1", "0"}, {"a", "4"},
		{"1", "10000"},
	} {
		_, out, code := runHeavyScriptIn(t, dir, "heavy-hookmut.sh",
			"go", args, "GITHUB_ACTIONS=true", "RUNNER_TEMP="+dir)
		if code != 2 || !strings.Contains(out, "usage: heavy-hookmut.sh") {
			t.Errorf("bad args %v: got %d: %s", args, code, out)
		}
	}

	cases := []struct {
		name, mapBody, want string
	}{
		{"missing script", "scripts/nope.sh TestX\n",
			"mutation map script is missing: scripts/nope.sh"},
		{"missing regex", "scripts/m.sh\n",
			"map line has no test regex: scripts/m.sh"},
	}
	for _, c := range cases {
		repo := t.TempDir()
		gitOrFail(t, repo, "init", "-q")
		writeAt(t, repo, "scripts/hookmut.map", c.mapBody)
		writeAt(t, repo, "scripts/m.sh",
			"#!/usr/bin/env bash\n[ \"$a\" -eq 1 ]\n")
		_, out, code := runHeavyScriptIn(t, repo, "heavy-hookmut.sh",
			"go", []string{"1", "1"}, "GITHUB_ACTIONS=true",
			"RUNNER_TEMP="+repo)
		if code != 1 || !strings.Contains(out, c.want) {
			t.Errorf("%s: got %d: %s", c.name, code, out)
		}
	}
}

// writeFakeAwk writes a stand-in awk in dir whose head runs before
// delegating to the real awk on PATH.
func writeFakeAwk(t *testing.T, dir, head string) {
	t.Helper()
	writeExec(t, filepath.Join(dir, "awk"), "#!/bin/bash\n"+head+
		"if [ -x /usr/bin/awk ]; then exec /usr/bin/awk \"$@\"; fi\n"+
		"PATH=\"${PATH#*:}\"\nexec awk \"$@\"\n")
}

// TC-254, REQ-00-153: a failing awk scan in emit_mutants fails closed
// with exit 1 and HEAVY FAIL instead of silently skipping that script.
func TestHookMutEmitFailureFailsClosed(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	gitOrFail(t, dir, "init", "-q")
	writeAt(t, dir, "scripts/hookmut.map",
		"scripts/a.sh TestA\nscripts/b.sh TestB\n")
	writeAt(t, dir, "scripts/a.sh",
		"#!/usr/bin/env bash\n[ \"$a\" -eq 1 ]\n")
	writeAt(t, dir, "scripts/b.sh",
		"#!/usr/bin/env bash\n[ \"$b\" -eq 2 ]\n")
	fb := filepath.Join(dir, "fakebin")
	writeExec(t, filepath.Join(fb, "go"), "#!/bin/bash\nexit 1\n")
	writeFakeAwk(t, fb, "for a in \"$@\"; do\n"+
		"  if [ \"$a\" = \"scripts/b.sh\" ]; then\n"+
		"    echo 'awk failed' >&2; exit 2\n  fi\ndone\n")
	pathEnv := "PATH=" + fb + string(os.PathListSeparator) +
		os.Getenv("PATH")
	_, out, code := runHeavyScriptIn(t, dir, "heavy-hookmut.sh",
		"unused", []string{"1", "1"}, "GITHUB_ACTIONS=true",
		"RUNNER_TEMP="+dir, pathEnv)
	if code != 1 || !strings.Contains(out, "HEAVY FAIL") ||
		!strings.Contains(out, "scripts/b.sh") {
		t.Fatalf("emit failure: got %d: %s", code, out)
	}
}

// TC-254, REQ-00-153: if awk fails inside apply_mutant (under disabled
// set -e), the mutant is marked UNAPPLIED, reported, and restored.
func TestHookMutApplyFailureMarksUnapplied(t *testing.T) {
	t.Parallel()
	orig := "#!/usr/bin/env bash\n[ \"$a\" -eq 1 ]\n"
	dir, pathEnv := writeHookMutCase(t, orig, "exit 1\n")
	writeFakeAwk(t, filepath.Join(dir, "fakego"),
		"case \"$*\" in *\"function mutate(\"*) exit 2 ;; esac\n")
	_, out, code := runHeavyScriptIn(t, dir, "heavy-hookmut.sh",
		"unused", []string{"1", "1"}, "GITHUB_ACTIONS=true",
		"RUNNER_TEMP="+dir, pathEnv)
	if code != 1 || !strings.Contains(out, "UNAPPLIED") {
		t.Fatalf("apply failure: got %d: %s", code, out)
	}
	raw, err := os.ReadFile(filepath.Join(dir, ".cache",
		"hookmut-1.json"))
	if err != nil {
		t.Fatalf("read hookmut-1.json: %v", err)
	}
	js := string(raw)
	if !strings.Contains(js, `"unapplied":1`) ||
		!strings.Contains(js, `"killed":0`) {
		t.Errorf("hookmut-1.json: got %s", js)
	}
	got, err := os.ReadFile(filepath.Join(dir, "scripts", "m.sh"))
	if err != nil || string(got) != orig {
		t.Errorf("scripts/m.sh: err=%v got=%q want=%q", err, got, orig)
	}
}

// checkHookMutSignal verifies sig restores m.sh and cleans temp files.
func checkHookMutSignal(t *testing.T, script, sleepGo, sig string, want int) {
	t.Helper()
	orig := "#!/usr/bin/env bash\n[ \"$a\" -eq 1 ]\n"
	dir, pathEnv := writeHookMutCase(t, orig, sleepGo)
	ready := filepath.Join(t.TempDir(), "ready")
	env := []string{
		"GITHUB_ACTIONS=true", "RUNNER_TEMP=" + dir,
		"READY=" + filepath.ToSlash(ready), pathEnv,
	}
	out, code := runSignalDriver(t, dir, script, sig, ready, "",
		[]string{"1", "1"}, env)
	if code != want {
		t.Fatalf("%s: exit %d, want %d; out=%s", sig, code, want, out)
	}
	got, err := os.ReadFile(filepath.Join(dir, "scripts", "m.sh"))
	if err != nil || string(got) != orig {
		t.Fatalf("%s: m.sh not restored: err=%v got=%q", sig, err, got)
	}
	assertNoGlobMatches(t, "hookmut "+sig,
		filepath.Join(dir, ".cache"), "hookmut-*")
}

// checkDiffSignal verifies sig removes base and heavy-diff.* dirs.
func checkDiffSignal(t *testing.T, script, sleepGo, sig string, want int) {
	t.Helper()
	dir, base, pathEnv := diffRepo(t, sleepGo)
	writeAt(t, dir, "scripts/cpu-plan.sh", "#!/usr/bin/env bash\necho 1\n")
	ready := filepath.Join(t.TempDir(), "ready")
	env := []string{
		"GITHUB_ACTIONS=true", "BASE_READ=ok", "BASE=" + base,
		"RUNNER_TEMP=" + filepath.ToSlash(dir),
		"READY=" + filepath.ToSlash(ready), pathEnv,
	}
	out, code := runSignalDriver(t, dir, script, sig, ready, "", nil, env)
	if code != want {
		t.Fatalf("%s: exit %d, want %d; out=%s", sig, code, want, out)
	}
	if _, err := os.Stat(filepath.Join(dir, "base")); !os.IsNotExist(err) {
		t.Errorf("%s: base dir still exists: %v", sig, err)
	}
	assertNoGlobMatches(t, "diff "+sig, dir, "heavy-diff.*")
}

// TC-254, REQ-00-153: INT, TERM, and HUP during heavy-hookmut.sh
// restore the mutated script and remove temp files; during
// heavy-diff.sh they remove the archived base folder; both exit 130,
// 143, or 129.
func TestHeavySignalCleanup(t *testing.T) {
	t.Parallel()
	sleepGo := "printf '%s\\n' \"$$\" > \"$READY.p\" && " +
		"mv \"$READY.p\" \"$READY\"\nexec sleep 30\n"
	t.Run("hookmut", func(t *testing.T) {
		t.Parallel()
		script := repoScript(t, "heavy-hookmut.sh")
		for _, sc := range signalExitCases {
			checkHookMutSignal(t, script, sleepGo, sc.sig, sc.want)
		}
	})
	t.Run("diff", func(t *testing.T) {
		t.Parallel()
		script := repoScript(t, "heavy-diff.sh")
		for _, sc := range signalExitCases {
			checkDiffSignal(t, script, sleepGo, sc.sig, sc.want)
		}
	})
}
