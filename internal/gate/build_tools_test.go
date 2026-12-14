// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"path/filepath"
	"strings"
	"testing"
)

func runBuildToolCheck(path, body string) *Report {
	r := &Report{}
	idx := &Index{Entries: []Entry{{
		Path: path, Content: []byte(body),
	}}}
	CheckBuildTools(idx, r)
	return r
}

// REQ-00-089, TC-94: Bazel and Dagger files are banned.
func TestTC94BazelAndDaggerBanned(t *testing.T) {
	t.Parallel()
	bad := []string{
		"WORKSPACE", "WORKSPACE.bazel", "MODULE.bazel",
		"BUILD.bazel", "BUILD", "sub/BUILD", ".bazelrc",
		".bazelversion", ".bazelignore", "dagger.json",
		"ci/dagger.cue", "tools/rules.bazel", ".dagger/x.cue",
		"ci/.dagger/plan.cue",
	}
	for _, p := range bad {
		if r := runBuildToolCheck(p, ""); r.OK() {
			t.Errorf("%s should be rejected", p)
		}
	}
	r := &Report{}
	CheckBuildTools(&Index{Entries: []Entry{{
		Path: "WORKSPACE", Deleted: true,
	}}}, r)
	if !r.OK() {
		t.Fatalf("deleted WORKSPACE should pass: %+v", r.Findings)
	}
}

// REQ-00-089, TC-93: Buck2 configs and Starlark must stay local-only.
func TestTC93Buck2LocalOnly(t *testing.T) {
	t.Parallel()
	bad := []string{
		"[buck2_re_client]\n",
		"remote_execution = true\n",
		"re_address = example.invalid:443\n",
		"cas_address = example.invalid:443\n",
		"action_cache_address = example.invalid:443\n",
		"use_remote_execution = True\n",
		"remote_cache = true\n",
		"http_cache = true\n",
	}
	for _, body := range bad {
		for _, p := range []string{".buckconfig", "BUCK", "rules.bzl"} {
			if r := runBuildToolCheck(p, body); r.OK() {
				t.Errorf("%s with %q should fail", p, body)
			}
		}
	}
	good := "# [buck2_re_client]\n# remote_cache = true\n" +
		"[cache]\nmode = dir\nstore_address = local\n"
	for _, p := range []string{".buckconfig", "BUCK", "rules.bzl"} {
		if r := runBuildToolCheck(p, good); !r.OK() {
			t.Fatalf("%s clean failed: %+v", p, r.Findings)
		}
	}
}

// REQ-00-093, TC-99: lefthook skip/only, local overrides, and env
// bypasses are banned.
func TestTC99LefthookBypassGuard(t *testing.T) {
	t.Parallel()
	for _, p := range []string{
		"lefthook-local.yml", "lefthook-local.yaml",
		".lefthook-local.yml", ".lefthook-local.yaml",
		"lefthook-local.toml", ".lefthook-local.toml",
		"lefthook-local.json", ".lefthook-local.json",
	} {
		if r := runBuildToolCheck(p, ""); r.OK() {
			t.Errorf("%s should be rejected", p)
		}
	}
	badYAML := []string{
		"pre-commit:\n  skip: true\n",
		"pre-commit:\n  'only':\n    - main\n",
		"pre-commit:\n  \"skip\":\n    - merge\n",
		"pre-commit:\n  commands:\n    - skip: true\n",
		"pre-commit:\n  only: [main]\n",
		"pre-commit: { skip: true }\n",
		"extends:\n  - base.yml\n",
		"remotes:\n  - git_url: https://example.invalid/r\n",
		"x: &anc\n  run: echo ok\n",
		"pre-commit:\n  <<: *anc\n",
	}
	for _, body := range badYAML {
		if r := runBuildToolCheck("lefthook.yml", body); r.OK() {
			t.Errorf("lefthook.yml %q should fail", body)
		}
	}
	goodYAML := "# {skip: true} &anc\npre-commit:\n  commands:\n" +
		"    gate:\n      run: scripts/gate.sh && echo \"*.go\"\n"
	if r := runBuildToolCheck("lefthook.yml", goodYAML); !r.OK() {
		t.Fatalf("clean lefthook.yml failed: %+v", r.Findings)
	}
}

// REQ-00-093, TC-99: TOML and JSON lefthook configs enforce the same keys.
func TestTC99LefthookTOMLAndJSON(t *testing.T) {
	t.Parallel()
	badTOML := []string{
		"skip = true\n",
		"only = [\"main\"]\n",
		"extends = [\"base.toml\"]\n",
		"[[remotes]]\ngit_url = \"https://example.invalid/r\"\n",
		"jobs = [{ name = \"a\", skip = {} }]\n",
		"jobs = [{ msg = \"x\\\"y\", skip = {} }]\n",
		"jobs = [{ skip.a = true }]\n",
		"jobs = [{ skip.a = {} }]\n",
		"jobs = [{ \"skip\".a = {} }]\n",
		"jobs = [{ only.a = {} }]\n",
		`jobs = [{ run = """a"b""", skip = {} }]` + "\n",
		`jobs = [{ run = '''a'b''', only = [] }]` + "\n",
		"pre-commit = [\n",
		"jobs = [{ name = \"a\"\n",
	}
	for _, body := range badTOML {
		if r := runBuildToolCheck("lefthook.toml", body); r.OK() {
			t.Errorf("lefthook.toml %q should fail", body)
		}
	}
	goodTOML := "[pre-commit.commands.gate]\nrun = \"scripts/gate.sh\"\n" +
		"jobs = [{ msg = 'echo \"skip=1\"' }]\n"
	if r := runBuildToolCheck(".lefthook.toml", goodTOML); !r.OK() {
		t.Fatalf("clean .lefthook.toml failed: %+v", r.Findings)
	}
	checkBannedInlineTOMLCases(t)
	badJSON := []string{
		`{"pre-commit":{"skip":true}}`,
		`{"pre-commit":{"only":["main"]}}`,
		`{"extends":["base.json"]}`,
		`{"remotes":[{"git_url":"https://example.invalid/r"}]}`,
		`{bad`,
	}
	for _, body := range badJSON {
		if r := runBuildToolCheck("lefthook.json", body); r.OK() {
			t.Errorf("lefthook.json %q should fail", body)
		}
	}
	goodJSON := `{"pre-commit":{"commands":{"gate":{"run":"scripts/gate.sh"}}}}`
	if r := runBuildToolCheck(".lefthook.json", goodJSON); !r.OK() {
		t.Fatalf("clean .lefthook.json failed: %+v", r.Findings)
	}
}

func checkBannedInlineTOMLCases(t *testing.T) {
	t.Helper()
	cases := []struct{ in, want string }{
		{`[{ msg = "x\"y", skip = {} }]`, "skip"},
		{`[{ msg = "echo \"skip=1\"" }]`, ""},
		{`[{ run = """a"b""", skip = {} }]`, "skip"},
		{`[{ run = """a\""""", skip = {} }]`, "skip"},
		{`[{ run = '''a'b''', only = [] }]`, "only"},
		{`[{ run = """a"b""" }]`, ""},
		{`[{ run = '''a'b''' }]`, ""},
	}
	for _, tc := range cases {
		if got := bannedInlineTOMLKey(tc.in); got != tc.want {
			t.Errorf("bannedInlineTOMLKey(%s) = %q, want %q",
				tc.in, got, tc.want)
		}
	}
}

// REQ-00-093, TC-99: Lefthook env bypasses and UTF-8 İ safety.
func TestTC99LefthookEnvBypass(t *testing.T) {
	t.Parallel()
	lhName := "LEFT" + "HOOK"
	bad := []string{
		lhName + "=0 git commit -m x\n",
		"export " + lhName + "=\"0\"\n",
		`export "` + lhName + `"=0` + "\n",
		`"` + lhName + `": "0"` + "\n",
		lhName + "_EXCLUDE=lint git commit\n",
		"İ " + lhName + "=0 git commit\n",
		"İ;" + lhName + "=0 git commit\n",
		"ȺȺ " + lhName + "=0 git commit\n",
	}
	for _, body := range bad {
		for _, p := range []string{
			"scripts/x.sh", "scripts/hooks/pre-commit.sh",
			".github/workflows/ci.yml", ".github/actions/run/action.yml",
			"lefthook.yml", "BUCK", "rules.bzl",
		} {
			if r := runBuildToolCheck(p, body); r.OK() {
				t.Errorf("%s with %q should fail", p, body)
			}
		}
	}
	good := "# " + lhName + "=0\nunset " + lhName + "\n" + lhName + "=\n" +
		"İİ" + lhName + "=\nİİ " + lhName + "=\nȺȺ " + lhName + "=\n" +
		"export " + lhName + "_EXCLUDE=\n" + lhName + "_EXCLUDE=\"\"\n"
	if r := runBuildToolCheck("scripts/x.sh", good); !r.OK() {
		t.Fatalf("clearing %s failed: %+v", lhName, r.Findings)
	}
}

// ADR-0006: GoReleaser only packages prebuilt Buck2 outputs locally.
func TestBuildToolsGoReleaser(t *testing.T) {
	t.Parallel()
	bad := []string{
		"dockers:\n  - image: x\n",
		"docker_manifests:\n  - name_template: x\n",
		"kos:\n  - main: ./cmd/x\n",
		"snapcrafts:\n  - name: x\n",
		"publishers:\n  - name: x\n",
		"announce:\n  slack:\n    enabled: true\n",
		"blobs:\n  - provider: s3\n",
		"builds:\n  - id: lm\n    main: ./cmd/lm\n",
		"builds:\n  - id: a\n    builder: prebuilt\n  - id: b\n",
		"builds:\n  - id: a\n    hooks:\n      pre:\n        builder: prebuilt\n" +
			"release:\n  disable: true\n",
		"builds:\n  - id: lm\n    builder: prebuilt\n",
		"release:\n  draft: true\n",
		"release:\n  github:\n    disable: true\n",
		"release: {}\narchives:\n  - format: tar.gz\n",
		"builds:\n  - id: lm\n    builder: prebuilt\narchives:\n" +
			"  - format: tar.gz\n    files: [LICENSE]\nrelease:\n  disable: true\n",
		"x: &anc\n  id: lm\nrelease:\n  disable: true\n",
		"builds:\n  - *anc\nrelease:\n  disable: true\n",
		"builds:\n  - id: lm # main\n      builder: prebuilt\n" +
			"release:\n  disable: true\n",
		"builds:\n  - id: lm\n    builder: prebuilt\n" +
			"release:\n  disable: true\nrelease:\n  disable: true\n",
		"release:\n  - disable: true\n",
	}
	for _, body := range bad {
		for _, p := range []string{
			".goreleaser.yaml", "goreleaser.yml", "goreleaser.yaml",
			"GoReleaser.yml", "GoReleaser.yaml",
		} {
			if r := runBuildToolCheck(p, body); r.OK() {
				t.Errorf("%s %q should fail", p, body)
			}
		}
	}
	good := "# dockers: {} &anc\nbuilds:\n  - id: lm # main\n" +
		"    builder: prebuilt\n    goos:\n      - linux\n" +
		"  - id: win\n    builder: prebuilt\n" +
		"archives:\n  - format: tar.gz\n    name_template: \"{{ .ProjectName }}\"\n" +
		"release:\n  disable: true\n"
	if r := runBuildToolCheck(".goreleaser.yaml", good); !r.OK() {
		t.Fatalf("clean goreleaser failed: %+v", r.Findings)
	}
}

// REQ-00-088, TC-92: unpinned tool downloads and wrong SHAs fail.
func TestTC92UnpinnedDownloadsFail(t *testing.T) {
	t.Parallel()
	sha := strings.Repeat("a", 64)
	bad := []string{
		"curl -fsSL https://example.invalid/buck2.zst -o buck2.zst\n",
		"wget https://example.invalid/lefthook -O lefthook\n",
		"Invoke-WebRequest https://example.invalid/goreleaser.zip\n",
		"gh release download v2.0.0 -R org/buck2\n",
		"gh release -R org/buck2 download v2.0.0\n",
		"curl -fsSL https://sh.rustup.rs | sh\n",
		"curl -fsSL https://example.invalid/elan-init.sh | sh\n",
		"https://example.invalid/kani-0.50.tar.gz\n",
		"https://example.invalid/cuda-toolkit.run\n",
		"https://example.invalid/lean-4.14.tar.gz\n",
		"https://example.invalid/nvcc-pkg.tar.gz\n",
		"https://example.invalid/compute-sanitizer.run\n",
		"rustup toolchain install stable\n",
		"elan toolchain install stable\n",
		"rustup-init -y\n",
		"elan-init -y\n",
		"TOOL=reindeer\n\ncurl -fsSL \"$URL\" -o out\n",
		"curl -fsSL \"$URL\" -o out\nmv out lean\n",
		"curl -fsSL https://example.invalid/buck2 -o b\n" +
			"echo '" + sha + "  b' | sha256sum -c -\n\n" +
			"curl -fsSL https://example.invalid/reindeer -o r\n",
		"export RUSTUP_AUTO_INSTALL=0\n\nrustup toolchain install stable\n",
	}
	for _, body := range bad {
		if r := runBuildToolCheck("scripts/get.sh", body); r.OK() {
			t.Errorf("unpinned %q should fail", body)
		}
	}
	for _, p := range []string{
		".github/actions/setup/action.yml", "BUCK", "rules.bzl",
		"lefthook.yml", "lefthook.toml", "lefthook.json",
	} {
		body := "curl -fsSL https://example.invalid/reindeer -o r\n"
		if r := runBuildToolCheck(p, body); r.OK() {
			t.Errorf("%s unpinned reindeer should fail", p)
		}
	}
}

// REQ-00-088, TC-92: workflow step and blank-line stanza isolation.
func TestTC92WorkflowStanzaIsolation(t *testing.T) {
	t.Parallel()
	sha := strings.Repeat("a", 64)
	bad := []string{
		"jobs:\n  x:\n    steps:\n" +
			"      - name: a\n        run: echo '" + sha + "' | sha256sum\n" +
			"      - name: b\n        run: curl https://example.invalid/reindeer\n",
		"jobs:\n  x:\n    steps:\n      - run: |\n" +
			"          curl -fsSL https://example.invalid/buck2 -o b\n\n" +
			"          echo '" + sha + "  b' | sha256sum -c -\n",
		"jobs:\n  x:\n    steps:\n" +
			"      - name: a\n        env:\n          RUSTUP_AUTO_INSTALL: \"0\"\n" +
			"        run: echo ok\n" +
			"      - run: rustup toolchain install stable\n",
	}
	for _, wf := range bad {
		if r := runBuildToolCheck(".github/workflows/ci.yml", wf); r.OK() {
			t.Errorf("workflow %q should fail", wf)
		}
	}
}

// REQ-00-088, TC-92: ADR assets require exact SHA-256 and sha256sum.
func TestTC92PinnedADRAssets(t *testing.T) {
	t.Parallel()
	goodSHA := cat("bee8117b790b6bf39f6c94ae2c4e3a11",
		"05db940c2fd4ede2e8624b34acb0d8e8")
	wrongSHA := strings.Repeat("0", 64)
	url := "https://example.invalid/buck2-x86_64-unknown-linux-gnu.zst"
	if r := runBuildToolCheck("scripts/get.sh",
		"curl -fsSL "+url+" -o b.zst\n"+
			"echo '"+wrongSHA+"  b.zst' | sha256sum -c -\n"); r.OK() {
		t.Fatal("wrong ADR SHA-256 should fail")
	}
	if r := runBuildToolCheck("scripts/get.sh",
		"curl -fsSL "+url+" -o b.zst\n"+
			"# "+goodSHA+" sha256sum\n"); r.OK() {
		t.Fatal("commented SHA-256 verification should fail")
	}
	okBody := "curl -fsSL \\\n  " + url + " \\\n  -o b.zst\n" +
		"echo '" + goodSHA + "  b.zst' | sha256sum -c -\n"
	if r := runBuildToolCheck("scripts/get.sh", okBody); !r.OK() {
		t.Fatalf("valid ADR pin failed: %+v", r.Findings)
	}
	okMac := "curl -fsSL " + url + " -o b.zst\n" +
		"echo '" + goodSHA + "  b.zst' | shasum -a 256 -c -\n"
	if r := runBuildToolCheck("scripts/get.sh", okMac); !r.OK() {
		t.Fatalf("shasum -a 256 failed: %+v", r.Findings)
	}
	okAuto := "export RUSTUP_AUTO_INSTALL=0\n" +
		"export ELAN_AUTO_INSTALL=0\n" +
		"rustup toolchain install 1.85.0\n" +
		"elan toolchain install v4.14.0\n"
	if r := runBuildToolCheck("scripts/setup.sh", okAuto); !r.OK() {
		t.Fatalf("auto-install=0 failed: %+v", r.Findings)
	}
	wf := "jobs:\n  x:\n    steps:\n      - run: echo ok\n" +
		"        # https://example.invalid/buck2\n" +
		"      - env:\n          URL: https://api.github.com/repos/buck2\n"
	if r := runBuildToolCheck(".github/workflows/x.yml", wf); !r.OK() {
		t.Fatalf("non-download workflow failed: %+v", r.Findings)
	}
}

// FullIndex of the real repository must pass with zero findings.
func TestBuildToolsRealRepoPasses(t *testing.T) {
	t.Parallel()
	root := filepath.Join("..", "..")
	idx, err := LoadIndex(root)
	if err != nil {
		t.Fatal(err)
	}
	full, err := FullIndex(root, idx)
	if err != nil {
		t.Fatal(err)
	}
	r := &Report{}
	CheckBuildTools(full, r)
	if !r.OK() {
		t.Fatalf("real repo failed CheckBuildTools: %+v",
			r.Findings)
	}
}

// TestPinnedADRPairsAre64Hex checks every ADR SHA-256 pin is 64 hex.
func TestPinnedADRPairsAre64Hex(t *testing.T) {
	t.Parallel()
	if len(pinnedADRPairs)%2 != 0 {
		t.Fatalf("odd pinnedADRPairs length: %d", len(pinnedADRPairs))
	}
	for i := 0; i < len(pinnedADRPairs); i += 2 {
		sha := pinnedADRPairs[i+1]
		if len(sha) != 64 || !isHexSHA(sha[:40]) || !isHexSHA(sha[24:]) {
			t.Errorf("%s pin %q is not 64 hex", pinnedADRPairs[i], sha)
		}
	}
}
