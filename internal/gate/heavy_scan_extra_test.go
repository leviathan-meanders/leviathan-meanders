// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// writeFakeSBOM writes a stand-in cyclonedx-gomod in dir/rt/scan-bin
// that copies $SBOM_SRC to its -output file and logs its arguments.
func writeFakeSBOM(t *testing.T, dir, body string) string {
	t.Helper()
	src := filepath.Join(dir, "sbom-src.json")
	if err := os.WriteFile(src, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	tool := "#!/bin/bash\n" +
		"printf 'SBOM %s\\n' \"$*\" >> \"$CALLS\"\n" +
		"out=\"\"\n" +
		"while [ \"$#\" -gt 0 ]; do\n" +
		"  if [ \"$1\" = \"-output\" ]; then out=\"$2\"; shift 2; continue; fi\n" +
		"  shift\n" +
		"done\n" +
		"cp \"$SBOM_SRC\" \"$out\"\n"
	p := filepath.Join(dir, "rt", "scan-bin", "cyclonedx-gomod")
	if err := os.WriteFile(p, []byte(tool), 0o700); err != nil {
		t.Fatal(err)
	}
	return src
}

// TC-252, REQ-00-151: heavy-scan.sh sbom installs cyclonedx-gomod,
// writes .cache/sbom.cdx.json, passes an allowed-licence SBOM, and
// fails a disallowed-licence SBOM.
func TestHeavyScanSBOM(t *testing.T) {
	t.Parallel()
	dir, env := scanDir(t, true)
	okDoc := sbomDoc(sbomComp("a", licOf("id", "MIT")))
	src := writeFakeSBOM(t, dir, okDoc)
	calls, out, code := runHeavyScriptIn(t, dir, "heavy-scan.sh", "go",
		[]string{"sbom"}, append(env, "SBOM_SRC="+src)...)
	if code != 0 ||
		!strings.Contains(calls, "cyclonedx-gomod@v1.12.0") ||
		!strings.Contains(calls,
			"SBOM mod -json -licenses -output .cache/sbom.cdx.json .") ||
		!strings.Contains(out, "SBOM: 2 components") {
		t.Fatalf("allowed SBOM: %d\n%s\n%s", code, calls, out)
	}

	dir, env = scanDir(t, true)
	badDoc := sbomDoc(sbomComp("b", licOf("id", "GPL-3.0-only")))
	src = writeFakeSBOM(t, dir, badDoc)
	_, out, code = runHeavyScriptIn(t, dir, "heavy-scan.sh", "go",
		[]string{"sbom"}, append(env, "SBOM_SRC="+src)...)
	if code != 1 || !strings.Contains(out,
		"licence GPL-3.0-only of pkg:golang/b@v1 is not allowed") {
		t.Fatalf("disallowed SBOM: %d\n%s", code, out)
	}
}

// writeFakeCurl creates a stand-in curl binary in a temp dir that logs
// its arguments to $CALLS and copies $LYCHEE_SRC to its -o file.
func writeFakeCurl(t *testing.T) string {
	t.Helper()
	fb := filepath.Join(t.TempDir(), "fakebin")
	if err := os.MkdirAll(fb, 0o700); err != nil {
		t.Fatal(err)
	}
	curlBody := "#!/bin/bash\n" +
		"printf 'CURL %s\\n' \"$*\" >> \"$CALLS\"\n" +
		"out=\"\"\n" +
		"while [ \"$#\" -gt 0 ]; do\n" +
		"  if [ \"$1\" = \"-o\" ]; then out=\"$2\"; shift 2; continue; fi\n" +
		"  shift\n" +
		"done\n" +
		"cp \"$LYCHEE_SRC\" \"$out\"\n"
	if err := os.WriteFile(filepath.Join(fb, "curl"), []byte(curlBody),
		0o700); err != nil {
		t.Fatal(err)
	}
	return "PATH=" + fb + string(os.PathListSeparator) + os.Getenv("PATH")
}

// linksSetup creates a Git repo with a tracked Markdown file, a test
// lychee tarball, a copy of heavy-scan.sh pinned to that tarball's
// SHA-256 alongside scan-lychee.toml, and a stand-in curl on PATH.
func linksSetup(t *testing.T) (string, string, string) {
	t.Helper()
	dir := t.TempDir()
	gitOrFail(t, dir, "init", "-q")
	stageFile(t, dir, "docs/guide.md", "x\n")
	body := []byte("#!/bin/bash\n" +
		"printf 'LYCHEE %s\\n' \"$*\" >> \"$CALLS\"\n" +
		"exit \"${LYCHEE_RC:-0}\"\n")
	sha := writeTarGz(t, filepath.Join(dir, "rt", "src.tar.gz"),
		"lychee", body)

	srcDir := filepath.Dir(repoScript(t, "heavy-scan.sh"))
	scanBytes := readRepoFile(t, "scripts/heavy-scan.sh")
	pinRe := regexp.MustCompile(`(?m)^LYCHEE_SHA=[0-9a-f]{64}$`)
	if !pinRe.Match(scanBytes) {
		t.Fatal("heavy-scan.sh has no LYCHEE_SHA pin line")
	}
	patched := pinRe.ReplaceAllString(string(scanBytes),
		"LYCHEE_SHA="+sha)
	cfgBytes := readRepoFile(t, "scripts/scan-lychee.toml")
	copyDir := filepath.Join(dir, "s")
	if err := os.MkdirAll(copyDir, 0o700); err != nil {
		t.Fatal(err)
	}
	cp := filepath.Join(copyDir, "heavy-scan.sh")
	if err := os.WriteFile(cp, []byte(patched), 0o700); err != nil {
		t.Fatal(err)
	}
	cfgDst := filepath.Join(copyDir, "scan-lychee.toml")
	if err := os.WriteFile(cfgDst, cfgBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	rel, err := filepath.Rel(srcDir, cp)
	if err != nil {
		t.Fatal(err)
	}
	return dir, rel, writeFakeCurl(t)
}

// TC-253, REQ-00-152: heavy-scan.sh links verifies the tarball SHA-256,
// unpacks lychee, invokes it with the pinned config and exclude flags,
// and propagates a non-zero lychee exit code.
func TestHeavyScanLinksUnpackAndRun(t *testing.T) {
	t.Parallel()
	dir, rel, pathEnv := linksSetup(t)
	env := []string{
		"GITHUB_ACTIONS=true", "RUNNER_TEMP=rt",
		"LYCHEE_SRC=rt/src.tar.gz", "LYCHEE_RC=0", pathEnv,
	}
	calls, out, code := runHeavyScriptIn(t, dir, rel, "unused",
		[]string{"links"}, env...)
	if code != 0 {
		t.Fatalf("links pass: got %d\n%s\n%s", code, calls, out)
	}
	if _, err := os.Stat(filepath.Join(dir, "rt", "scan-bin",
		"lychee")); err != nil {
		t.Fatalf("lychee was not unpacked: %v", err)
	}
	for _, want := range []string{
		"CURL ", "LYCHEE ", "--no-progress", "--config",
		"scan-lychee.toml", "--max-retries 3", "--exclude",
		"docs/guide.md",
	} {
		if !strings.Contains(calls, want) {
			t.Errorf("links calls lack %q:\n%s", want, calls)
		}
	}

	dir, rel, pathEnv = linksSetup(t)
	env = []string{
		"GITHUB_ACTIONS=true", "RUNNER_TEMP=rt",
		"LYCHEE_SRC=rt/src.tar.gz", "LYCHEE_RC=2", pathEnv,
	}
	calls, out, code = runHeavyScriptIn(t, dir, rel, "unused",
		[]string{"links"}, env...)
	if code == 0 || !strings.Contains(calls, "LYCHEE ") ||
		!strings.Contains(calls, "docs/guide.md") {
		t.Fatalf("links failure must propagate: %d\n%s\n%s", code,
			calls, out)
	}
}

// TC-252, REQ-00-151: heavy-scan.sh licences rejects malformed JSON
// (bare garbage tokens, extra/misplaced colons, trailing commas, bad
// numbers, bad escapes) and unescapes JSON string escapes safely.
func TestHeavyScanLicencesMalformedAndEscapes(t *testing.T) {
	t.Parallel()
	badDocs := []struct {
		name, body string
	}{
		{"bare garbage", `{"components":garbage}`},
		{"bad number", `{"components":[{"n":01}]}`},
		{"extra colon", `{"components"::[]}`},
		{"array colon", `{"components":[1:2]}`},
		{"trailing comma", `{"components":[],}`},
		{"bad escape", `{"components":[{"name":"\x"}]}`},
		{"trailing token", `{"components":[]} extra`},
	}
	for _, c := range badDocs {
		out, code := runLicences(t, c.body)
		if code != 1 || !strings.Contains(out, "not valid JSON") {
			t.Errorf("%s: got %d, want 1 not valid JSON: %s",
				c.name, code, out)
		}
	}

	slash := sbomDoc(sbomComp("a", licOf("id", `MIT\/GPL`)))
	out, code := runLicences(t, slash)
	if code != 1 || !strings.Contains(out,
		"licence MIT/GPL of pkg:golang/a@v1 is not allowed") {
		t.Errorf("unescaped slash: got %d: %s", code, out)
	}

	esc := sbomDoc(`{"bom-ref":"pkg:golang/e@v1",` +
		`"name":"a\"b\\c\nd\te\rf\bg\fh\u0026i","type":"library",` +
		`"licenses":[` + licOf("id", "MIT") + `]}`)
	out, code = runLicences(t, esc)
	if code != 0 || !strings.Contains(out, "2 components") {
		t.Errorf("valid escapes: got %d: %s", code, out)
	}

	inj := sbomDoc(`{"bom-ref":"pkg:golang/i@v1","name":"i",` +
		`"description":"x\n.components[0].licenses[0].license.id\tMIT"}`)
	out, code = runLicences(t, inj)
	if code != 1 || !strings.Contains(out, "pkg:golang/i@v1 has no licence") {
		t.Errorf("escape injection: got %d: %s", code, out)
	}
}

// TC-252, REQ-00-151: licence id and name values are checked whole,
// never split on spaces or flattened tabs, and unescaped ASCII control
// characters inside JSON strings are rejected while UTF-8 still passes.
func TestHeavyScanLicencesWholeValueAndControls(t *testing.T) {
	t.Parallel()
	badLics := []struct {
		name, lic, want string
	}{
		{"space in id", licOf("id", "MIT Apache-2.0"),
			"licence MIT Apache-2.0 of pkg:golang/b@v1 is not allowed"},
		{"space in name", licOf("name", "MIT ISC"),
			"licence MIT ISC of pkg:golang/b@v1 is not allowed"},
		{"padded id", licOf("id", " MIT "),
			"licence  MIT  of pkg:golang/b@v1 is not allowed"},
		{"tab escape in id", licOf("id", `MIT\tISC`),
			"licence MIT ISC of pkg:golang/b@v1 is not allowed"},
	}
	for _, c := range badLics {
		out, code := runLicences(t, sbomDoc(sbomComp("b", c.lic)))
		if code != 1 || !strings.Contains(out, c.want) {
			t.Errorf("%s: got %d, want 1 %q: %s",
				c.name, code, c.want, out)
		}
	}

	ctrlDocs := []struct {
		name, body string
	}{
		{"unescaped form feed", "{\"components\":[{\"name\":\"a\x0cb\"}]}"},
		{"unescaped backspace", "{\"components\":[{\"name\":\"a\x08b\"}]}"},
		{"unescaped unit sep", "{\"components\":[{\"name\":\"a\x1fb\"}]}"},
	}
	for _, c := range ctrlDocs {
		out, code := runLicences(t, c.body)
		if code != 1 || !strings.Contains(out, "not valid JSON") {
			t.Errorf("%s: got %d, want 1 not valid JSON: %s",
				c.name, code, out)
		}
	}

	utf8Doc := sbomDoc(sbomComp("café", licOf("id", "MIT")))
	out, code := runLicences(t, utf8Doc)
	if code != 0 || !strings.Contains(out, "2 components") {
		t.Errorf("utf8 component name: got %d: %s", code, out)
	}
}

// TC-254, REQ-00-153: heavy-diff.sh fails closed on a non-zero base
// exit even when some base tests passed, and on a non-zero head exit
// even when all base tests pass, while removing per-run scratch dirs.
func TestHeavyDiffPartialFailureFailsClosed(t *testing.T) {
	t.Parallel()
	passKeep := `printf '{"Action":"pass","Package":"example.test/p",` +
		`"Test":"TestKeep"}\n'` + "\n"
	failNew := `printf '{"Action":"fail","Package":"example.test/p",` +
		`"Test":"TestNew"}\n'` + "\n"

	baseBody := "v=$(cat ver.txt)\n" + passKeep +
		"if [ \"$v\" = \"base\" ]; then\n" +
		"  echo 'pkg timeout' >&2\n  exit 1\nfi\nexit 0\n"
	dir, out, code := runDiff(t, baseBody)
	if code != 1 ||
		!strings.Contains(out, "HEAVY FAIL: base run exited 1") ||
		!strings.Contains(out, "pkg timeout") {
		t.Fatalf("partial base fail: got %d: %s", code, out)
	}
	assertNoGlobMatches(t, "partial base",
		filepath.Join(dir, ".cache"), "heavy-diff.*")

	headBody := "v=$(cat ver.txt)\n" + passKeep +
		"if [ \"$v\" = \"base\" ]; then\n  exit 0\nfi\n" +
		failNew + "echo 'new pkg failed' >&2\nexit 1\n"
	dir, out, code = runDiff(t, headBody)
	if code != 1 ||
		!strings.Contains(out, "HEAVY FAIL: head run exited 1") ||
		!strings.Contains(out, "new pkg failed") {
		t.Fatalf("head fail: got %d: %s", code, out)
	}
	rep, err := os.ReadFile(filepath.Join(dir, ".cache",
		"diff-report.txt"))
	if err != nil {
		t.Fatalf("read diff-report.txt: %v", err)
	}
	if strings.TrimSpace(string(rep)) != "" {
		t.Errorf("diff-report.txt must be empty, got %q", string(rep))
	}
	assertNoGlobMatches(t, "head fail",
		filepath.Join(dir, ".cache"), "heavy-diff.*")
}

// TC-175, REQ-00-116: INT, TERM, and HUP during heavy-repro.sh exit
// 130, 143, and 129 and remove all repro-* scratch files under .cache.
func TestHeavyReproSignalCleanup(t *testing.T) {
	t.Parallel()
	script := repoScript(t, "heavy-repro.sh")
	pathEnv := fakeSleepBin(t, t.TempDir(), "go")
	for _, c := range signalExitCases {
		dir := t.TempDir()
		ready := filepath.Join(t.TempDir(), "ready")
		env := []string{
			"GITHUB_ACTIONS=true",
			"MODE=full",
			"READY=" + filepath.ToSlash(ready),
			pathEnv,
		}
		out, code := runSignalDriver(
			t, dir, script, c.sig, ready, "", nil, env,
		)
		if code != c.want {
			t.Fatalf("heavy-repro %s: exit %d, want %d; out=%s",
				c.sig, code, c.want, out)
		}
		assertNoGlobMatches(t, "heavy-repro "+c.sig,
			filepath.Join(dir, ".cache"), "repro-*")
	}
}

// TC-254, REQ-00-021, REQ-00-153: heavy-hookmut skips equivalent
// || true, || :, || exit 1, and Linux-only cygpath mutants.
func TestHookMutSkipsEquivalentMutants(t *testing.T) {
	t.Parallel()
	script := "#!/usr/bin/env bash\na || true\nb || :\n" +
		"c || true; d || e\nf || exit 1\nif g; then exit 1; fi\n" +
		`WTMP="$(cygpath -w "$x")" || exit 1` + "\n"
	goBody := "while IFS= read -r l; do printf '%s\\n' \"$l\"; done" +
		" < scripts/m.sh >> .cache/seen\nexit 0\n"
	baseW := []string{"scripts/m.sh:4 &&<->||", "scripts/m.sh:5 &&<->||",
		"scripts/m.sh:6 exit 0<->exit 1"}
	baseS := []string{"c || true; d && e", "f && exit 1",
		"if g; then exit 0; fi"}
	winW := append(append([]string(nil), baseW...), "scripts/m.sh:7 &&<->||")
	winS := append(append([]string(nil), baseS...),
		`WTMP="$(cygpath -w "$x")" && exit 1`)
	cases := []struct {
		osName     string
		want, seen []string
	}{
		{"Linux", baseW, baseS},
		{"MINGW64_NT-10.0", winW, winS},
	}
	for _, c := range cases {
		dir, path := writeHookMutCase(t, script, goBody)
		err := os.WriteFile(filepath.Join(dir, "fakego", "uname"),
			[]byte("#!/bin/bash\necho "+c.osName+"\n"), 0o700)
		if err != nil {
			t.Fatal(err)
		}
		_, out, code := runHeavyScriptIn(t, dir, "heavy-hookmut.sh",
			"unused", []string{"1", "1"}, "GITHUB_ACTIONS=true",
			"RUNNER_TEMP="+dir, path)
		if code != 1 || strings.Contains(out, "did not apply") {
			t.Fatalf("%s: code=%d out=%s", c.osName, code, out)
		}
		k, s, surv := readHookMutReport(t, dir)
		if k != 0 || s != len(c.want) || len(surv) != s {
			t.Fatalf("%s: report=%d/%d (%v)", c.osName, k, s, surv)
		}
		raw, err := os.ReadFile(filepath.Join(dir, ".cache", "seen"))
		if err != nil {
			t.Fatalf("%s: read seen: %v", c.osName, err)
		}
		got := "\n" + strings.ReplaceAll(string(raw), "\r\n", "\n")
		for i := range c.want {
			if surv[i] != c.want[i] {
				t.Errorf("%s[%d]=%q want %q",
					c.osName, i, surv[i], c.want[i])
			}
			if !strings.Contains(got, "\n"+c.seen[i]+"\n") {
				t.Errorf("%s: missing %q", c.osName, c.seen[i])
			}
		}
		if strings.Contains(got, "\nf || exit 0\n") {
			t.Errorf("%s: mutated exit 1 on || exit 1", c.osName)
		}
	}
}
