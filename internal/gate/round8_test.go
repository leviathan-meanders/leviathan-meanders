// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"fmt"
	"strings"
	"testing"
)

// sup8 is one table row: a file path and the file body to check.
type sup8 struct {
	path, body string
}

// wf8 wraps env lines and step lines in a small GitHub workflow, so
// each row only spells out the part that matters.
func wf8(env, steps string) string {
	var b strings.Builder
	b.WriteString("on: push\njobs:\n  b:\n    runs-on: ubuntu-24.04\n")
	if env != "" {
		b.WriteString("    env:\n")
		b.WriteString(env)
	}
	b.WriteString("    steps:\n")
	if steps == "" {
		steps = "      - run: cargo build\n"
	}
	b.WriteString(steps)
	return b.String()
}

const wfPath8 = ".github/workflows/x.yml"

// badShell8 lists shell bypasses that name a flag variable. Each must
// be refused. Under the pinned-run design (REQ-00-104) the cases that
// hid -A or --skip in a plain command line (quote removal, escapes,
// redirections, a heredoc fed to a shell, an open quote) were
// dropped: the owner approves every script by hash, and that review
// is the authority for command lines.
func badShell8() []sup8 {
	sh := func(body string) sup8 { return sup8{"x.sh", body + "\n"} }
	hook := func(body string) sup8 {
		return sup8{"scripts/hooks/pre-push.sh",
			"#!/bin/sh\n" + body + "\n"}
	}
	return []sup8{
		sh(`export RUSTFLAGS=-''Awarnings`),
		sh(`RUSTFLAGS+=" -Awarnings" cargo build`),
		sh(`printf -v RUSTFLAGS %s -Awarnings`),
		sh(`export CARGO_ALIAS_CHK="clippy -- -Awarnings"`),
		sh("echo \"RUSTFLAGS<<EOF\" >> \"$GITHUB_ENV\"\n" +
			"echo -Awarnings >> \"$GITHUB_ENV\"\n" +
			"echo EOF >> \"$GITHUB_ENV\""),
		sh(`echo "RUSTFLAGS=-Awarnings" >> "$GITHUB_ENV"`),
		sh("export RUSTFLAGS=\"-Dx\n-Awarnings\""),
		sh(`export RUSTC_WRAPPER=scripts/w.sh`),
		sh(`RUSTC_BOOTSTRAP=1 cargo build`),
		sh(`RUSTC=/tmp/rustc cargo build`),
		sh(`export rustc=x`),
		sh(`GOFLAGS=-skip=TestX go test ./...`),
		sh(`export GOFLAGS=-run=^$`),
		sh(`unset -v RUSTFLAGS`),
		sh(`export RUSTFLAGS= # clear it`),
		sh(`export RUSTFLAGS=;`),
		sh(`export CARGO_BUILD_RUSTC_WRAPPER=w`),
		sh(`CARGO_TARGET_X_RUSTFLAGS=-Aw cargo build`),
		sh(`declare -x RUSTDOCFLAGS=-Aw`),
		sh(`env RUSTFLAGS=-Aw cargo build`),
		sh(`cat <<EOF >> "$GITHUB_ENV"` + "\nRUSTFLAGS=-Aw\nEOF"),
		{"scripts/hooks/pre-commit.sh", "export RUSTFLAGS=-Aw\n"},
		hook(`export RUSTC_WRAPPER=scripts/w.sh`),
		hook(`GOFLAGS=-count=0 go test ./...`),
	}
}

// badYAML8 lists workflow bypasses that name a flag variable. Each
// must be refused. Run steps that hide -A in a command were dropped
// for the reason given above badShell8.
func badYAML8() []sup8 {
	env := func(lines string) sup8 { return sup8{wfPath8, wf8(lines, "")} }
	return []sup8{
		env("      \"RUSTFLAGS\": -Awarnings\n"),
		env("      'RUSTFLAGS': \"-A warnings\"\n"),
		env("      CARGO_PROFILE_DEV_RUSTFLAGS: -Awarnings\n"),
		env("      CARGO_ALIAS_CHK: clippy -- -Awarnings\n"),
		env("      RUSTFLAGS: |\n        -Awarnings\n"),
		env("      RUSTFLAGS: >\n        -Awarnings\n"),
		{wfPath8, "x: &f \"-Awarnings\"\n" +
			wf8("      RUSTFLAGS: *f\n", "")},
		env("      RUSTC_WRAPPER: w.sh\n"),
		{wfPath8, "on: push\nenv: { RUSTFLAGS: -Awarnings }\n" +
			"jobs:\n  b:\n    runs-on: ubuntu-24.04\n" +
			"    steps:\n      - run: cargo build\n"},
		env("      RUSTFLAGS: ${{ format('-{0}warnings','A') }}\n"),
		env("      RUSTC: /tmp/rustc\n"),
		env("      GOFLAGS: -skip=TestX\n"),
		env("      GOFLAGS: \"\"\n"),
		{wfPath8, wf8("", "      - run: |\n"+
			"          export GOFLAGS=-skip=X\n")},
	}
}

// badTOML8 lists Cargo and Rust bypasses. Each must be refused.
func badTOML8() []sup8 {
	ct := func(body string) sup8 { return sup8{"Cargo.toml", body} }
	cc := func(body string) sup8 {
		return sup8{".cargo/config.toml", body}
	}
	rs := func(body string) sup8 { return sup8{"src/lib.rs", body} }
	return []sup8{
		ct("lints = { rust.unsafe_code = \"allow\" }\n"),
		ct("[workspace]\nlints = { clippy.all = \"allow\" }\n"),
		ct("workspace = { lints.rust.x = \"allow\" }\n"),
		ct("[lib]\ntest = false\n"),
		ct("[[bin]]\nname = \"b\"\ndoctest = false\n"),
		ct("[package]\nname = \"p\"\nautotests = false\n"),
		cc("[build]\nrustc-wrapper = \"w.sh\"\n"),
		cc("[env]\nRUSTC_BOOTSTRAP = \"1\"\n"),
		cc("[build]\nrustflags = [\"-Zcrate-attr=allow(warnings)\"]\n"),
		cc("[alias]\nt = \"test -- --skip slow\"\n"),
		rs("#[cfg(all(any()))]\nfn t() {}\n"),
		rs("#[cfg(not(any(all())))]\nfn t() {}\n"),
		rs("#[cfg(not(true))]\nfn t() {}\n"),
		rs("#[cfg_attr(any(), ignore)]\n#[test]\nfn t() {}\n"),
	}
}

// good8 lists normal files that must pass.
func good8() []sup8 {
	sh := func(body string) sup8 { return sup8{"x.sh", body + "\n"} }
	return []sup8{
		sh("cargo clippy --fix --allow-dirty --allow-staged"),
		sh("cargo build 2>&1 | tee log"),
		sh("git add -A"),
		sh("zip -A x"),
		sh("grep -A 3 x f"),
		sh("cat <<'EOF'\nDon't panic\nEOF\ncargo build"),
		sh("export GOFLAGS=\nexport RUSTFLAGS=\nGOENV=off go test"),
		sh("unset RUSTFLAGS RUSTDOCFLAGS RUSTC_WRAPPER RUSTC"),
		sh("cargo rustc -- -D warnings\nrustc --version"),
		sh("cargo +nightly fuzz run parse"),
		sh("go test -run TestX ./..."),
		{"scripts/hooks/pre-commit.sh", "#!/bin/sh\ngit add -A\n"},
		{wfPath8, wf8("", "      - run: |\n"+
			"          cat <<'EOF'\n          Don't panic\n"+
			"          EOF\n          cargo build\n"+
			"          zip -A x\n")},
		{wfPath8, wf8("", "      - run: |\n"+
			"          export GOFLAGS=\n          go test ./...\n")},
		{wfPath8, wf8("", "      - run: cargo clippy --target "+
			"${{ matrix.target }} -- -D warnings\n")},
		{wfPath8, wf8("", "      - uses: actions/checkout@"+
			strings.Repeat("ab12", 10)+"\n")},
		{"Cargo.toml", "[[bench]]\nname = \"b\"\nharness = false\n"},
		{"Cargo.toml", "[lints.rust]\nunsafe_code = \"forbid\"\n"},
		{"Cargo.toml", "[package.metadata]\nx = 1.5\n"},
		{"Cargo.toml", "[package.metadata]\nd = 1979-05-27\n"},
		{"Cargo.toml", "[package]\nname = \"p\"\nversion = \"0.1.0\"\n" +
			"\n[dependencies]\n" +
			"serde = { version = \"1\", features = [\"derive\"] }\n"},
	}
}

// TC-115 round 8: flag names in scripts and workflows, quoted keys,
// inline tables, and fixed cfg conditions are all refused.
func TestRound8BypassesFail(t *testing.T) {
	var all []sup8
	all = append(all, badShell8()...)
	all = append(all, badYAML8()...)
	all = append(all, badTOML8()...)
	if len(all) < 45 {
		t.Fatalf("only %d bad cases", len(all))
	}
	for i, c := range all {
		if r := checkSup(c.path, c.body); r.OK() {
			t.Errorf("bad case %d (%s) passed:\n%s", i, c.path, c.body)
		}
	}
}

// TC-115 round 8: ordinary commands and Cargo files are not flagged.
func TestRound8GoodInputsPass(t *testing.T) {
	all := good8()
	if len(all) < 20 {
		t.Fatalf("only %d good cases", len(all))
	}
	for i, c := range all {
		if r := checkSup(c.path, c.body); !r.OK() {
			t.Errorf("good case %d (%s) failed: %+v\n%s",
				i, c.path, r, c.body)
		}
	}
}

// lcg8 is a fixed linear congruential generator, so the random test
// is the same on every run.
type lcg8 struct{ s uint64 }

func (g *lcg8) next(n int) int {
	g.s = g.s*6364136223846793005 + 1442695040888963407
	return int((g.s >> 33) % uint64(n))
}

// rand8Pieces mixes single special characters with words the readers
// look for, so random inputs reach deep into the parsers.
var rand8Pieces = []string{
	"\"", "'", "\\", "$", "-", "A", "{", "}", "[", "]", "=", "#",
	"|", "&", "<", ">", "(", ")", "\n", " ", "\t", ";", ":", "*",
	",", "`", "\u00a0", "\r", "!", "%", "+", "x", "EOF",
	"cargo ", "clippy ", "test ", "go ", "-- ", "--skip ", "RUSTFLAGS",
	"<<", "run: ", "env:", "lints", "allow", "[lints.rust]", "\"\"\"",
	"'''", "&f", "*f", "${{", "}}", "$'", "-Awarnings", "\\x2d",
}

// rand8Input builds one short pseudo-random input.
func rand8Input(g *lcg8) string {
	var b strings.Builder
	n := 1 + g.next(24)
	for i := 0; i < n; i++ {
		b.WriteString(rand8Pieces[g.next(len(rand8Pieces))])
	}
	return b.String()
}

// TC-115 round 8: no reader panics on odd input.
func TestRound8NoPanicOnRandomInput(t *testing.T) {
	paths := []string{"x.sh", "x.yml", "Cargo.toml", "x.rs",
		"scripts/hooks/pre-commit.sh"}
	g := &lcg8{s: 0x5eed}
	for i := 0; i < 2000; i++ {
		in := rand8Input(g)
		for _, p := range paths {
			if msg := noPanic8(p, in); msg != "" {
				t.Fatalf("%s panicked on %q: %s", p, in, msg)
			}
		}
	}
}

// noPanic8 runs one check and turns a panic into a message.
func noPanic8(path, body string) (msg string) {
	defer func() {
		if v := recover(); v != nil {
			msg = fmt.Sprint(v)
		}
	}()
	checkSup(path, body)
	return ""
}
