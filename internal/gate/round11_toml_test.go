// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"strings"
	"testing"
)

// tomlCase is one TOML file and the finding text it must give, or ""
// when it must pass.
type tomlCase struct{ path, body, want string }

// runTOMLCases checks every case with tomlSuppressed.
func runTOMLCases(t *testing.T, cases []tomlCase) {
	t.Helper()
	for _, c := range cases {
		f := tomlSuppressed(c.path, []byte(c.body))
		if c.want == "" {
			if f.Line != 0 {
				t.Errorf("%s %q must pass, got %+v", c.path, c.body, f)
			}
			continue
		}
		if f.Line == 0 || !strings.Contains(f.Rule, c.want) {
			t.Errorf("%s %q: got %+v, want %q", c.path, c.body, f, c.want)
		}
	}
}

// TC-115 round 11: --force-warn is a banned flag in every flags key.
func TestRound11ForceWarn(t *testing.T) {
	cfg := ".cargo/config.toml"
	runTOMLCases(t, []tomlCase{
		{cfg, "[build]\nrustflags = [\"--force-warn\", \"clippy::all\"]\n",
			"--force-warn"},
		{cfg, "[build]\nrustflags = \"--force-warn=clippy::unwrap_used\"\n",
			"--force-warn"},
		{cfg, "[build]\nrustdocflags = [\"--force-warn\", \"x\"]\n",
			"--force-warn"},
		{cfg, "[env]\nRUSTFLAGS = \"--force-warn dead_code\"\n",
			"--force-warn"},
		{cfg, "[alias]\nc = \"clippy -- --force-warn x\"\n", "--force-warn"},
		{cfg, "[build]\nrustflags = [\"-D\", \"warnings\", \"-W\", \"x\"]\n",
			""},
	})
	if !isBannedFlagToken("--force-warn") ||
		!isBannedFlagToken("--force-warn=x") ||
		isBannedFlagToken("--force-warning-free") {
		t.Error("isBannedFlagToken is wrong for --force-warn")
	}
}

// TC-115 round 11: a test filter is refused in every flags value, and
// rustdocflags may not pass --test-args or --no-run.
func TestRound11TestArgs(t *testing.T) {
	cfg := ".cargo/config.toml"
	runTOMLCases(t, []tomlCase{
		{cfg, "[build]\nrustdocflags = [\"--test-args=--skip=x\"]\n",
			"--test-args"},
		{cfg, "[build]\nrustdocflags = [\"--test-args\", \"none\"]\n",
			"--test-args"},
		{cfg, "[build]\nrustdocflags = \"--test-args --skip\"\n",
			"--test-args"},
		{cfg, "[build]\nrustflags = [\"--skip\", \"x\"]\n", "--skip"},
		{cfg, "[env]\nRUSTDOCFLAGS = \"--no-run\"\n", "--no-run"},
		{cfg, "[build]\nrustdocflags = [\"-D\", \"warnings\"]\n", ""},
	})
}

// TC-115 round 11: harness = false passes only on a [[bench]] target.
func TestRound11Harness(t *testing.T) {
	m := "engine_rust/Cargo.toml"
	runTOMLCases(t, []tomlCase{
		{m, "[[test]]\nname = \"t\"\npath = \"tests/t.rs\"\nharness = false\n",
			harnessMsg},
		{m, "[lib]\nharness = false\n", harnessMsg},
		{m, "[[bin]]\nname = \"b\"\nharness = false\n", harnessMsg},
		{m, "[[example]]\nname = \"e\"\nharness = false\n", harnessMsg},
		{m, "test = [{ name = \"t\", harness = false }]\n", harnessMsg},
		{m, "[lib]\nharness = \"false\"\n", harnessMsg},
		{m, "[[bench]]\nname = \"b\"\nharness = false\n", ""},
		{m, "bench = [{ name = \"b\", harness = false }]\n", ""},
		{m, "[lib]\nharness = true\n", ""},
	})
}

// TC-118 round 11: Rust tool configs, build.rs, and every executable
// file are owner-pinned.
func TestRound11OwnerPinnedKinds(t *testing.T) {
	yes := []string{"rust-toolchain", "a/rust-toolchain.toml",
		".cargo/config", "engine_rust/.cargo/config.toml", "CLIPPY.toml",
		"a/.clippy.toml", "rustfmt.toml", "b/.rustfmt.toml", "deny.toml",
		".cargo/audit.toml", "audit.toml", "engine_rust/x/build.rs",
		"Build.RS", "x/.Cargo/Config.toml"}
	no := []string{"engine_rust/src/build_x.rs", "config.toml",
		"engine_rust/cargo/config.toml", "a/rustfmt.toml.bak",
		"Cargo.toml", "engine_rust/src/lib.rs"}
	for _, p := range yes {
		if !isOwnerPinned(p) || !needsOwnerPin(p, "100644") {
			t.Errorf("%s must be owner-pinned", p)
		}
	}
	for _, p := range no {
		if isOwnerPinned(p) || needsOwnerPin(p, "100644") {
			t.Errorf("%s must not be owner-pinned", p)
		}
	}
	if !needsOwnerPin("tools/ld.conf", "100755") {
		t.Error("an executable file must be owner-pinned")
	}
	pins := map[string]string{"tools/ok.txt": "1"}
	cases := []struct{ p, sha, mode, want string }{
		{"tools/ld.conf", "1", "100755", unpinnedMsg},
		{"tools/ok.txt", "1", "100755", ""},
		{"tools/ok.txt", "2", "100755", "a pinned CI file changed"},
		{"deny.toml", "1", "100644", unpinnedMsg},
		{"tools/ld.conf", "1", "100644", ""},
	}
	for _, c := range cases {
		got, _ := pinFinding(c.p, c.sha, c.mode, pins)
		if (c.want == "") != (got == "") || !strings.Contains(got, c.want) {
			t.Errorf("%s %s: got %q, want %q", c.p, c.mode, got, c.want)
		}
	}
}
