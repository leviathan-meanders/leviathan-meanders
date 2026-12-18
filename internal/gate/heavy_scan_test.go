// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// scanDir makes a Git folder with go.mod and stand-in scan tools in
// RUNNER_TEMP/scan-bin; each exits with $TOOL_RC (0 by default).
func scanDir(t *testing.T, gomod bool) (string, []string) {
	t.Helper()
	dir := t.TempDir()
	gitOrFail(t, dir, "init", "-q")
	if gomod {
		if err := os.WriteFile(filepath.Join(dir, "go.mod"),
			[]byte("module x\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		gitOrFail(t, dir, "add", "go.mod")
	}
	rt := filepath.Join(dir, "rt")
	tools := filepath.Join(rt, "scan-bin")
	if err := os.MkdirAll(tools, 0o700); err != nil {
		t.Fatal(err)
	}
	tool := "#!/bin/bash\nprintf 'TOOL %s\\n' \"$*\" >> \"$CALLS\"\n" +
		"exit \"${TOOL_RC:-0}\"\n"
	for _, n := range []string{"gitleaks", "osv-scanner",
		"cyclonedx-gomod"} {
		if err := os.WriteFile(filepath.Join(tools, n), []byte(tool),
			0o700); err != nil {
			t.Fatal(err)
		}
	}
	return dir, []string{"GITHUB_ACTIONS=true", "RUNNER_TEMP=" + rt}
}

// TC-251, REQ-00-149 to REQ-00-151: each scan installs its pinned tool
// and fails when the tool finds something; the vulnerability scan
// refuses a tree with no lockfile.
func TestHeavyScanTools(t *testing.T) {
	t.Parallel()
	for kind, pin := range map[string]string{
		"secrets": "gitleaks/v8@v8.30.1",
		"vulns":   "osv-scanner/v2/cmd/osv-scanner@v2.7.1",
	} {
		dir, env := scanDir(t, true)
		calls, out, code := runHeavyScriptIn(t, dir, "heavy-scan.sh",
			"go", []string{kind}, env...)
		if code != 0 || !strings.Contains(calls, "install ") ||
			!strings.Contains(calls, pin) {
			t.Errorf("%s: %d %s %s", kind, code, calls, out)
		}
		dir, env = scanDir(t, true)
		if _, out, code = runHeavyScriptIn(t, dir, "heavy-scan.sh", "go",
			[]string{kind}, append(env, "TOOL_RC=1")...); code == 0 {
			t.Errorf("%s: a finding must fail: %s", kind, out)
		}
	}
	dir, env := scanDir(t, true)
	calls, _, _ := runHeavyScriptIn(t, dir, "heavy-scan.sh", "go",
		[]string{"secrets"}, env...)
	if !strings.Contains(calls, "--redact") {
		t.Errorf("gitleaks must redact: %s", calls)
	}
	dir, env = scanDir(t, true)
	calls, _, _ = runHeavyScriptIn(t, dir, "heavy-scan.sh", "go",
		[]string{"vulns"}, env...)
	if !strings.Contains(calls, "--lockfile go.mod") {
		t.Errorf("osv must scan go.mod: %s", calls)
	}
	dir, env = scanDir(t, false)
	_, out, code := runHeavyScriptIn(t, dir, "heavy-scan.sh", "go",
		[]string{"vulns"}, env...)
	if code != 1 || !strings.Contains(out, "no lockfile") {
		t.Errorf("no lockfile: %d %s", code, out)
	}
}

// sbomComp is one CycloneDX component; lic is its "licenses" items.
func sbomComp(name, lic string) string {
	s := `{"bom-ref":"pkg:golang/` + name + `@v1","name":"` + name +
		`","type":"library"`
	if lic != "" {
		s += `,"licenses":[` + lic + `]`
	}
	return s + "}"
}

// licOf is a CycloneDX licence item: key is "id", "name", or
// "expression".
func licOf(key, v string) string {
	if key == "expression" {
		return `{"expression":"` + v + `"}`
	}
	return `{"license":{"` + key + `":"` + v + `"}}`
}

// sbomDoc is an SBOM whose root module is Apache-2.0.
func sbomDoc(comps ...string) string {
	return "{\n  \"metadata\": {\"component\":\n    " +
		sbomComp("root", licOf("id", "Apache-2.0")) +
		"},\n  \"components\": [\n    " +
		strings.Join(comps, ",\n    ") + "\n  ]\n}\n"
}

// runLicences writes body as an SBOM and runs the licence check.
func runLicences(t *testing.T, body string) (string, int) {
	t.Helper()
	dir, env := scanDir(t, false)
	p := filepath.Join(dir, "sbom.json")
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	_, out, code := runHeavyScriptIn(t, dir, "heavy-scan.sh", "go",
		[]string{"licences", p}, env...)
	return out, code
}

// TC-252, REQ-00-151: the SBOM licence check reads each component on
// its own. Allowed ids and expressions pass; another licence, a
// non-SPDX name, a WITH exception, one unlicensed component next to a
// licensed one, a blank id or name, an operator-only expression, a
// licence item with no term, a component with no scalar field or that
// is not an object, an unlicensed nested component, no component, bad
// JSON, and a missing SBOM fail. Tool entries are not components.
func TestHeavyScanLicences(t *testing.T) {
	t.Parallel()
	mit := sbomComp("a", licOf("id", "MIT"))
	for _, c := range []struct {
		body, want string
		code       int
	}{
		{sbomDoc(mit, sbomComp("b", licOf("expression",
			"(MIT OR Apache-2.0)"))), "3 components", 0},
		{sbomDoc(mit, sbomComp("b", licOf("id", "GPL-3.0-only"))),
			"licence GPL-3.0-only of pkg:golang/b@v1", 1},
		{sbomDoc(mit, sbomComp("b", "")),
			"pkg:golang/b@v1 has no licence", 1},
		{sbomDoc(mit, sbomComp("b", licOf("name", "Custom"))),
			"licence Custom of", 1},
		{sbomDoc(sbomComp("b", licOf("expression", "GPL-3.0-or-later"))),
			"licence GPL-3.0-or-later", 1},
		{sbomDoc(sbomComp("b", licOf("expression",
			"Apache-2.0 WITH LLVM-exception"))), "licence WITH", 1},
		{sbomDoc(mit, sbomComp("b", licOf("id", "MIT")+","+
			licOf("id", "AGPL-3.0"))), "licence AGPL-3.0", 1},
		{sbomDoc(mit, sbomComp("b", licOf("id", ""))),
			"licence (empty) of pkg:golang/b@v1", 1},
		{sbomDoc(mit, sbomComp("b", licOf("name", " "))),
			"licence (empty) of pkg:golang/b@v1", 1},
		{sbomDoc(mit, sbomComp("b", licOf("expression", "AND"))),
			"licence (empty) of pkg:golang/b@v1", 1},
		{sbomDoc(mit, sbomComp("b", licOf("id", "MIT")+",{}")),
			"licence (empty) of pkg:golang/b@v1", 1},
		{sbomDoc(mit, "{}"), ".components[1] has no licence", 1},
		{sbomDoc(mit, `"x"`), ".components[1] has no licence", 1},
		{sbomDoc(mit, `{"components":[{"x":{}}]}`),
			".components[1].components[0] has no licence", 1},
		{sbomDoc(`{"name":"n","licenses":[` + licOf("id", "MIT") +
			`],"components":[` + sbomComp("c", licOf("id", "GPL-2.0")) +
			`]}`), "licence GPL-2.0 of pkg:golang/c@v1", 1},
		{strings.Replace(sbomDoc(mit), `"metadata": {`,
			`"metadata": {"tools":{"components":[{"name":"t"}]},`, 1),
			"2 components", 0},
		{`{"components":[]}`, "names no component", 1},
		{`{"components":[{"name":"x"`, "not valid JSON", 1},
		{`{"components":[{"name":"x"]}`, "not valid JSON", 1},
	} {
		out, code := runLicences(t, c.body)
		if code != c.code || !strings.Contains(out, c.want) {
			t.Errorf("%s: got %d, want %d %q: %s", c.body, code, c.code,
				c.want, out)
		}
	}
	dir, env := scanDir(t, false)
	_, out, code := runHeavyScriptIn(t, dir, "heavy-scan.sh", "go",
		[]string{"licences", filepath.Join(dir, "none.json")}, env...)
	if code != 1 || !strings.Contains(out, "SBOM is missing") {
		t.Errorf("missing SBOM: %d %s", code, out)
	}
}

// TC-251, TC-259, REQ-00-149, REQ-00-150, REQ-00-152, REQ-00-159:
// each scanner gets its owner-pinned config and no allow comment, osv
// never gets the Lake manifest, and a tree holding a file a scanner
// would read by itself to hide a finding is refused before the tool
// is installed.
func TestHeavyScanPinnedConfigs(t *testing.T) {
	t.Parallel()
	for kind, want := range map[string][]string{
		"secrets": {"scan-gitleaks.toml", "--ignore-gitleaks-allow",
			"--gitleaks-ignore-path"},
		"vulns": {"--config", "scan-osv.toml"},
	} {
		dir, env := scanDir(t, true)
		stageFile(t, dir, "proofs/lake-manifest.json", "x\n")
		calls, out, code := runHeavyScriptIn(t, dir, "heavy-scan.sh",
			"go", []string{kind}, env...)
		for _, w := range want {
			if code != 0 || !strings.Contains(calls, w) {
				t.Errorf("%s: want %s: %d %s %s", kind, w, code, calls, out)
			}
		}
		if strings.Contains(calls, "lake-manifest") {
			t.Errorf("%s: osv must not get the Lake manifest", kind)
		}
	}
	for _, kind := range []string{"secrets", "vulns", "links"} {
		for _, hider := range []string{".gitleaks.toml",
			"docs/.gitleaksignore", "go/osv-scanner.toml", "lychee.toml",
			".lycheeignore"} {
			dir, env := scanDir(t, true)
			stageFile(t, dir, hider, "x\n")
			calls, out, code := runHeavyScriptIn(t, dir, "heavy-scan.sh",
				"go", []string{kind}, env...)
			if code != 1 || !strings.Contains(out, hider+" would hide") ||
				strings.Contains(calls, "install") {
				t.Errorf("%s %s: %d %s %s", kind, hider, code, calls, out)
			}
		}
	}
}

// TC-251, TC-259, REQ-00-149, REQ-00-150, REQ-00-159: an untracked
// hider, one in any letter case, and one in a folder Git would quote
// are refused too, and a failed file list fails closed.
func TestHeavyScanHiderEdges(t *testing.T) {
	t.Parallel()
	for kind, hider := range map[string]string{
		"secrets": "sub/.gitleaksignore", "links": ".LycheeIgnore",
		"vulns": "a/OSV-Scanner.TOML",
	} {
		dir, env := scanDir(t, true)
		writeAt(t, dir, hider, "x\n")
		calls, out, code := runHeavyScriptIn(t, dir, "heavy-scan.sh",
			"go", []string{kind}, env...)
		if code != 1 || !strings.Contains(out, hider+" would") ||
			strings.Contains(calls, "install") {
			t.Errorf("untracked %s: %d %s %s", hider, code, calls, out)
		}
	}
	dir, env := scanDir(t, true)
	stageFile(t, dir, "dé x/osv-scanner.toml", "x\n")
	gitOrFail(t, dir, "config", "core.quotePath", "true")
	_, out, code := runHeavyScriptIn(t, dir, "heavy-scan.sh", "go",
		[]string{"vulns"}, env...)
	if code != 1 || !strings.Contains(out, "/osv-scanner.toml would") {
		t.Errorf("quoted hider: %d %s", code, out)
	}
	// The ceiling stops Git at the temp folder, so a temp folder inside
	// a checkout (Tier 2 puts it under .cache/tmp) is still not a repo.
	dir = t.TempDir()
	_, out, code = runHeavyScriptIn(t, dir, "heavy-scan.sh", "go",
		[]string{"secrets"}, "GITHUB_ACTIONS=true",
		"RUNNER_TEMP="+filepath.Join(dir, "rt"),
		"GIT_CEILING_DIRECTORIES="+filepath.Dir(dir))
	if code != 1 || !strings.Contains(out, "could not list") {
		t.Errorf("no Git: %d %s", code, out)
	}
}

// TC-251, TC-253, TC-259, REQ-00-149, REQ-00-152, REQ-00-159: a scan
// whose pinned config is missing fails before it installs anything,
// and lychee reads its pinned config.
func TestHeavyScanConfigMissing(t *testing.T) {
	t.Parallel()
	body := readRepoFile(t, "scripts/heavy-scan.sh")
	dir, env := scanDir(t, true)
	cp := filepath.Join(dir, "s", "heavy-scan.sh")
	if err := os.MkdirAll(filepath.Dir(cp), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cp, body, 0o700); err != nil {
		t.Fatal(err)
	}
	scripts := filepath.Dir(repoScript(t, "heavy-scan.sh"))
	rel, err := filepath.Rel(scripts, cp)
	if err != nil {
		t.Fatal(err)
	}
	for _, kind := range []string{"secrets", "vulns", "links"} {
		calls, out, code := runHeavyScriptIn(t, dir, rel, "go",
			[]string{kind}, env...)
		if code != 1 || !strings.Contains(out, "pinned config") ||
			strings.Contains(calls, "install") {
			t.Errorf("%s: %d %s %s", kind, code, calls, out)
		}
	}
	_, links, _ := strings.Cut(string(body), "scan_links() {")
	links, _, _ = strings.Cut(links, "\n}\n")
	if !strings.Contains(links, `--config "$HERE/scan-lychee.toml"`) {
		t.Error("lychee does not read its pinned config")
	}
}

// TC-253, REQ-00-152: the link scan refuses a lychee download that
// does not match its SHA-256 pin, before it runs anything.
func TestHeavyScanLinksPin(t *testing.T) {
	t.Parallel()
	dir, env := scanDir(t, true)
	calls, out, code := runHeavyScriptIn(t, dir, "heavy-scan.sh", "curl",
		[]string{"links"}, env...)
	if code == 0 || !strings.Contains(out, "does not match its pin") {
		t.Errorf("a bad download must fail: %d %s", code, out)
	}
	if !strings.Contains(calls, "lychee-v0.24.2/lychee-x86_64-unknown-"+
		"linux-gnu.tar.gz") {
		t.Errorf("wrong lychee URL: %s", calls)
	}
}

// TC-251: bad use exits 64, and the script refuses a developer PC.
func TestHeavyScanUsage(t *testing.T) {
	t.Parallel()
	dir, env := scanDir(t, false)
	if _, _, code := runHeavyScriptIn(t, dir, "heavy-scan.sh", "go",
		[]string{"nope"}, env...); code != 64 {
		t.Errorf("bad kind: got %d, want 64", code)
	}
	if _, out, code := runHeavyScript(t, "heavy-scan.sh", "go",
		[]string{"secrets"}); code != 2 ||
		!strings.Contains(out, "only on GitHub Actions") {
		t.Errorf("PC run: %d %s", code, out)
	}
}

// TC-254, REQ-00-153: heavy.yml calls the local scans workflow as one
// job that the report reads, and each scans job runs its script.
func TestHeavyScansWorkflow(t *testing.T) {
	t.Parallel()
	text := string(readRepoFile(t, ".github/workflows/heavy.yml"))
	if !strings.Contains(jobBlock(text, "scans"),
		"uses: ./.github/workflows/heavy-scans.yml") {
		t.Error("heavy.yml does not call heavy-scans.yml")
	}
	s := string(readRepoFile(t, ".github/workflows/heavy-scans.yml"))
	if !strings.Contains(s, "on:\n  workflow_call:\n") || !workflowOK(s) {
		t.Fatal("heavy-scans.yml is not a hardened reusable workflow")
	}
	for job, want := range map[string]string{
		"secrets": "scripts/heavy-scan.sh secrets",
		"vulns":   "scripts/heavy-scan.sh vulns",
		"sbom":    "scripts/heavy-scan.sh sbom",
		"links":   "scripts/heavy-scan.sh links",
		"hookmut": "scripts/heavy-hookmut.sh \"$SHARD\" 4",
		"diff":    "scripts/heavy-diff.sh",
	} {
		if !strings.Contains(jobBlock(s, job), want) {
			t.Errorf("the %s job does not run %s", job, want)
		}
	}
}

// TC-251, REQ-00-150: a failed lockfile listing fails closed even when
// git prints a lockfile before exiting non-zero, and never runs osv.
func TestHeavyScanLockfilesFailure(t *testing.T) {
	t.Parallel()
	dir, env := scanDir(t, true)
	bin := filepath.Join(dir, "bin")
	if err := os.MkdirAll(bin, 0o700); err != nil {
		t.Fatal(err)
	}
	fakeGit := "#!/bin/bash\n" +
		"if [ \"$1 $2 $3\" = \"ls-files -co -z\" ]; then exit 0; fi\n" +
		"if [ \"$1 $2 $3\" = \"ls-files -- go.mod\" ]; then\n" +
		"  printf 'go.mod\\n'; exit 2\nfi\nexit 99\n"
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte(fakeGit),
		0o700); err != nil {
		t.Fatal(err)
	}
	calls, out, code := runHeavyScriptIn(t, dir, "heavy-scan.sh", "go",
		[]string{"vulns"}, env...)
	want := "HEAVY FAIL: Git could not list the lockfiles."
	if code != 1 || !strings.Contains(out, want) {
		t.Fatalf("lockfiles fail: code=%d out=%s", code, out)
	}
	if strings.Contains(calls, "TOOL ") ||
		strings.Contains(calls, "scan source") {
		t.Errorf("osv-scanner must not run: %s", calls)
	}
}
