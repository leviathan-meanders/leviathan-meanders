// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TC-254, REQ-00-153: every hook mutation map entry names a real
// script and a test pattern that matches at least one real test, so
// no mutant runs zero tests and survives by accident.
func TestHookMutMap(t *testing.T) {
	t.Parallel()
	body := readRepoFile(t, "scripts/hookmut.map")
	var names []string
	files, err := filepath.Glob("*_test.go")
	if err != nil {
		t.Fatal(err)
	}
	fn := regexp.MustCompile(`(?m)^func (Test[A-Za-z0-9_]+)\(`)
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range fn.FindAllStringSubmatch(string(b), -1) {
			names = append(names, m[1])
		}
	}
	n := 0
	var prePush *regexp.Regexp
	for _, ln := range strings.Split(string(body), "\n") {
		f := strings.Fields(ln)
		if len(f) == 0 || strings.HasPrefix(f[0], "#") {
			continue
		}
		n++
		if len(f) != 2 {
			t.Errorf("bad map line %q", ln)
			continue
		}
		readRepoFile(t, f[0])
		re, err := regexp.Compile(f[1])
		if err != nil {
			t.Errorf("%s: %v", f[0], err)
			continue
		}
		if f[0] == "scripts/hooks/pre-push.sh" {
			prePush = re
		}
		hit := false
		for _, name := range names {
			hit = hit || re.MatchString(name)
		}
		if !hit {
			t.Errorf("%s: %s matches no test", f[0], f[1])
		}
	}
	if n == 0 {
		t.Fatal("the map is empty")
	}
	checkPrePushMap(t, prePush)
}

// checkPrePushMap ensures the pre-push.sh pattern matches every key
// pre-push test name, not just names ending in Hook.
func checkPrePushMap(t *testing.T, re *regexp.Regexp) {
	t.Helper()
	if re == nil {
		t.Fatal("scripts/hooks/pre-push.sh is missing from hookmut.map")
	}
	for _, want := range []string{
		"TestPrePushTier2RetriesOnce",
		"TestPrePushWatchNotPinned",
		"TestPrePushFreezeOnlyForMain",
		"TestHookBarePrePushCleanPass",
	} {
		if !re.MatchString(want) {
			t.Errorf("pre-push regex %s misses %s", re, want)
		}
	}
}

// TC-254: both scripts refuse a developer PC; the mutation script
// refuses a missing map; the diff skips when there is no tested base.
func TestHookMutAndDiffScripts(t *testing.T) {
	t.Parallel()
	for _, s := range []string{"heavy-hookmut.sh", "heavy-diff.sh"} {
		if _, out, code := runHeavyScript(t, s, "go",
			[]string{"1", "4"}); code != 2 ||
			!strings.Contains(out, "GitHub Actions") {
			t.Errorf("%s off Actions: %d %s", s, code, out)
		}
	}
	dir := t.TempDir()
	gitOrFail(t, dir, "init", "-q")
	if _, out, code := runHeavyScriptIn(t, dir, "heavy-hookmut.sh", "go",
		[]string{"1", "4"}, "GITHUB_ACTIONS=true",
		"RUNNER_TEMP="+dir); code == 0 ||
		!strings.Contains(out, "map is missing") {
		t.Errorf("missing map: %d %s", code, out)
	}
	for _, c := range []struct{ read, base, want string }{
		{"ok", "", "No earlier passed heavy run"},
	} {
		_, out, code := runHeavyScriptIn(t, dir, "heavy-diff.sh", "go",
			nil, "GITHUB_ACTIONS=true", "RUNNER_TEMP="+dir,
			"BASE_READ="+c.read, "BASE="+c.base)
		if code != 0 || !strings.Contains(out, c.want) {
			t.Errorf("base %q: %d %s", c.base, code, out)
		}
	}
}

// TC-254: the diff fails closed when the run history was not read or
// the base is not a commit ID, never skipping green.
func TestHeavyDiffFailsClosed(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	gitOrFail(t, dir, "init", "-q")
	for _, c := range []struct{ read, base, want string }{
		{"", "", "history was not read"},
		{"no", strings.Repeat("a", 64), "history was not read"},
		{"ok", "-x", "not a commit ID"},
		{"ok", "main", "not a commit ID"},
		{"ok", "a", "not a commit ID"},
		{"ok", strings.Repeat("a", 40), "not a commit ID"},
		{"ok", strings.Repeat("a", 65), "not a commit ID"},
	} {
		_, out, code := runHeavyScriptIn(t, dir, "heavy-diff.sh", "go",
			nil, "GITHUB_ACTIONS=true", "RUNNER_TEMP="+dir,
			"BASE_READ="+c.read, "BASE="+c.base)
		if code != 1 || !strings.Contains(out, c.want) {
			t.Errorf("read %q base %q: %d %s", c.read, c.base, code,
				out)
		}
	}
	s := string(readRepoFile(t, ".github/workflows/heavy-scans.yml"))
	for _, want := range []string{
		"if ! base=$(gh run list --repo \"$GITHUB_REPOSITORY\"",
		"cannot read the heavy run history",
		"echo \"read=ok\" >> \"$GITHUB_OUTPUT\"",
		"BASE_READ: ${{ steps.base.outputs.read }}",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("heavy-scans.yml lacks %q", want)
		}
	}
	if strings.Contains(s, "base=\"\"") {
		t.Error("heavy-scans.yml still turns a failed read into no base")
	}
}

// TC-254: a map that yields no mutant fails every shard, so the lane
// never passes with nothing tested.
func TestHookMutNoMutants(t *testing.T) {
	t.Parallel()
	for name, m := range map[string]string{
		"comments only": "# nothing here\n",
		"no operators":  "scripts/plain.sh TestX\n",
	} {
		dir := t.TempDir()
		gitOrFail(t, dir, "init", "-q")
		sd := filepath.Join(dir, "scripts")
		if err := os.MkdirAll(sd, 0o700); err != nil {
			t.Fatal(err)
		}
		for f, b := range map[string]string{
			"hookmut.map": m,
			"plain.sh":    "#!/usr/bin/env bash\necho hi\n",
		} {
			err := os.WriteFile(filepath.Join(sd, f), []byte(b), 0o600)
			if err != nil {
				t.Fatal(err)
			}
		}
		_, out, code := runHeavyScriptIn(t, dir, "heavy-hookmut.sh",
			"go", []string{"2", "4"}, "GITHUB_ACTIONS=true",
			"RUNNER_TEMP="+dir)
		if code != 1 || !strings.Contains(out, "yields no mutants") {
			t.Errorf("%s: %d %s", name, code, out)
		}
	}
}

// TC-254: the diff skips only a base that exists and is not an
// ancestor. A base this clone does not hold (git exits 128) fails
// closed instead of skipping green.
func TestHeavyDiffBaseInClone(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	runGit(t, dir, "init", "-q", "--object-format=sha256")
	runGit(t, dir, "config", "user.email", "t@example.com")
	runGit(t, dir, "config", "user.name", "t")
	runGit(t, dir, "commit", "-q", "--allow-empty", "-m", "a")
	base := strings.TrimSpace(gitOrFail(t, dir, "rev-parse", "HEAD"))
	if len(base) != 64 {
		t.Fatalf("not a SHA-256 commit ID: %q", base)
	}
	runGit(t, dir, "checkout", "-q", "--orphan", "other")
	runGit(t, dir, "commit", "-q", "--allow-empty", "-m", "b")
	for _, c := range []struct {
		base, want string
		code       int
	}{
		{base, "not an ancestor", 0},
		{strings.Repeat("a", 64), "not in this clone", 1},
	} {
		_, out, code := runHeavyScriptIn(t, dir, "heavy-diff.sh", "go",
			nil, "GITHUB_ACTIONS=true", "RUNNER_TEMP="+dir,
			"BASE_READ=ok", "BASE="+c.base)
		if code != c.code || !strings.Contains(out, c.want) {
			t.Errorf("base %q: %d %s", c.base, code, out)
		}
	}
}

// writeHookMutCase builds a repo with scripts/m.sh and a fake go
// binary; it returns the repo dir and a PATH entry finding fake go.
func writeHookMutCase(
	t *testing.T, script, goBody string,
) (string, string) {
	t.Helper()
	dir := t.TempDir()
	gitOrFail(t, dir, "init", "-q")
	sd := filepath.Join(dir, "scripts")
	fb := filepath.Join(dir, "fakego")
	for _, d := range []string{sd, fb} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	for f, b := range map[string]string{
		filepath.Join(sd, "hookmut.map"): "scripts/m.sh TestX\n",
		filepath.Join(sd, "m.sh"):        script,
		filepath.Join(fb, "go"):          "#!/bin/bash\n" + goBody,
	} {
		if err := os.WriteFile(f, []byte(b), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	return dir, "PATH=" + fb + string(os.PathListSeparator) +
		os.Getenv("PATH")
}

// writeHookMutRepo builds a repo with a two-mutant map and a fake go
// whose body is goBody; it returns the PATH entry that finds it.
func writeHookMutRepo(t *testing.T, goBody string) (string, string) {
	t.Helper()
	return writeHookMutCase(t, "#!/usr/bin/env bash\n"+
		"[ \"$a\" -eq 1 ]\n[ \"$b\" -eq 2 ]\n", goBody)
}

// readHookMutReport parses shard 1's JSON mutation report.
func readHookMutReport(t *testing.T, dir string) (int, int, []string) {
	t.Helper()
	p := filepath.Join(dir, ".cache", "hookmut-1.json")
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("read report: %v", err)
	}
	var r struct {
		Killed    int      `json:"killed"`
		Survived  int      `json:"survived"`
		Survivors []string `json:"survivors"`
	}
	if err := json.Unmarshal(b, &r); err != nil {
		t.Fatalf("bad report JSON %q: %v", b, err)
	}
	return r.Killed, r.Survived, r.Survivors
}

// TC-254: every applied mutant is tested; a mutant that does not
// change its line fails the shard instead of being skipped.
func TestHookMutUnapplied(t *testing.T) {
	t.Parallel()
	dir, path := writeHookMutRepo(t, "exit 1\n")
	_, out, code := runHeavyScriptIn(t, dir, "heavy-hookmut.sh",
		"unused", []string{"1", "1"}, "GITHUB_ACTIONS=true",
		"RUNNER_TEMP="+dir, path)
	if code != 0 || strings.Contains(out, "did not apply") {
		t.Errorf("all killed: %d %s", code, out)
	}
	// The fake go empties the backup, so the restore drops line 3
	// and the second mutant cannot apply.
	dir, path = writeHookMutRepo(t, "for f in .cache/hookmut-backup-*;"+
		" do printf '#!/bin/bash\\n' > \"$f\"; done\nexit 1\n")
	_, out, code = runHeavyScriptIn(t, dir, "heavy-hookmut.sh",
		"unused", []string{"1", "1"}, "GITHUB_ACTIONS=true",
		"RUNNER_TEMP="+dir, path)
	if code != 1 ||
		!strings.Contains(out, "mutant did not apply: scripts/m.sh:3") {
		t.Errorf("unapplied: %d %s", code, out)
	}
}

// TC-254: the 95% threshold passes at 19/20 (95%) and fails at
// 18/20 (90%) at the exact boundary check in heavy-hookmut.sh.
func TestHookMutThreshold(t *testing.T) {
	t.Parallel()
	script := "#!/usr/bin/env bash\n" +
		strings.Repeat("[ \"$a\" -eq 1 ]\n", 20)
	goBody := "f=.cache/calls; n=0\n" +
		"if [ -f \"$f\" ]; then read -r n < \"$f\"; fi\n" +
		"n=$((n + 1)); printf '%d\\n' \"$n\" > \"$f\"\n" +
		"if [ \"$n\" -le \"$KILL_N\" ]; then exit 1; fi\nexit 0\n"
	for _, c := range []struct {
		name, kill, want string
		code, k, s       int
	}{
		{"95pct pass", "19", "scripts/m.sh:21 -eq<->-ne", 0, 19, 1},
		{"90pct fail", "18", "score 18/20 is below 95%", 1, 18, 2},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			dir, path := writeHookMutCase(t, script, goBody)
			_, out, code := runHeavyScriptIn(t, dir,
				"heavy-hookmut.sh", "unused",
				[]string{"1", "1"}, "GITHUB_ACTIONS=true",
				"RUNNER_TEMP="+dir, "KILL_N="+c.kill, path)
			if code != c.code || !strings.Contains(out, c.want) {
				t.Errorf("code=%d want %d; out=%s",
					code, c.code, out)
			}
			if strings.Contains(out, "did not apply") {
				t.Errorf("unexpected unapplied: %s", out)
			}
			k, s, surv := readHookMutReport(t, dir)
			if k != c.k || s != c.s || len(surv) != c.s {
				t.Errorf("report=%d/%d (%d) want %d/%d",
					k, s, len(surv), c.k, c.s)
			}
		})
	}
}

// TC-254: all six non-eq mutation kinds (lt, gt, z, and, exit, bang)
// are scanned, mutated to the flipped operator, and reported.
func TestHookMutAllKinds(t *testing.T) {
	t.Parallel()
	cases := []struct {
		src, mutated, label string
	}{
		{`[ "$a" -lt 1 ]`, `[ "$a" -ge 1 ]`, `-lt<->-ge`},
		{`[ "$b" -ge 2 ]`, `[ "$b" -lt 2 ]`, `-lt<->-ge`},
		{`[ "$c" -gt 3 ]`, `[ "$c" -le 3 ]`, `-gt<->-le`},
		{`[ "$d" -le 4 ]`, `[ "$d" -gt 4 ]`, `-gt<->-le`},
		{`[ -z "$e" ]`, `[ -n "$e" ]`, `-z<->-n`},
		{`[ -n "$f" ]`, `[ -z "$f" ]`, `-z<->-n`},
		{`a1 && b1`, `a1 || b1`, `&&<->||`},
		{`a2 || b2`, `a2 && b2`, `&&<->||`},
		{`a3; exit 0`, `a3; exit 1`, `exit 0<->exit 1`},
		{`a4; exit 1`, `a4; exit 0`, `exit 0<->exit 1`},
		{`if ! a5; then :; fi`, `if  a5; then :; fi`, `drop !`},
	}
	var sb strings.Builder
	sb.WriteString("#!/usr/bin/env bash\n")
	for _, c := range cases {
		sb.WriteString(c.src + "\n")
	}
	goBody := "while IFS= read -r l; do printf '%s\\n' \"$l\"; done" +
		" < scripts/m.sh >> .cache/seen\nexit 0\n"
	dir, path := writeHookMutCase(t, sb.String(), goBody)
	_, out, code := runHeavyScriptIn(t, dir, "heavy-hookmut.sh",
		"unused", []string{"1", "1"}, "GITHUB_ACTIONS=true",
		"RUNNER_TEMP="+dir, path)
	wantFail := fmt.Sprintf("score 0/%d is below 95%%", len(cases))
	if code != 1 || !strings.Contains(out, wantFail) ||
		strings.Contains(out, "did not apply") {
		t.Fatalf("kinds run: code=%d out=%s", code, out)
	}
	k, s, surv := readHookMutReport(t, dir)
	if k != 0 || s != len(cases) || len(surv) != len(cases) {
		t.Fatalf("report=%d/%d (%d) want 0/%d",
			k, s, len(surv), len(cases))
	}
	raw, err := os.ReadFile(filepath.Join(dir, ".cache", "seen"))
	if err != nil {
		t.Fatalf("read seen: %v", err)
	}
	got := "\n" + strings.ReplaceAll(string(raw), "\r\n", "\n")
	for i, c := range cases {
		wantSurv := fmt.Sprintf("scripts/m.sh:%d %s", i+2, c.label)
		if surv[i] != wantSurv || !strings.Contains(out, wantSurv) {
			t.Errorf("case %d: got %q want %q",
				i, surv[i], wantSurv)
		}
		if !strings.Contains(got, "\n"+c.mutated+"\n") {
			t.Errorf("case %d: %q not seen", i, c.mutated)
		}
	}
}
