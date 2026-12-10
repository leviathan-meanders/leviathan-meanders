// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"strings"
	"testing"
)

// round9Case is one file body and the verdict it must get. An empty
// want means the body must pass; otherwise the first finding must
// hold want.
type round9Case struct {
	path, body, want string
}

// runRound9 checks every case through CheckSuppressions.
func runRound9(t *testing.T, cases []round9Case) {
	t.Helper()
	for _, c := range cases {
		r := checkSup(c.path, c.body)
		switch {
		case c.want == "" && !r.OK():
			t.Errorf("%s %q must pass: %+v", c.path, c.body, r.Findings)
		case c.want != "" && r.OK():
			t.Errorf("%s %q must fail with %q", c.path, c.body, c.want)
		case c.want != "" && !strings.Contains(r.Findings[0].Rule, c.want):
			t.Errorf("%s %q: want %q, got %q", c.path, c.body, c.want,
				r.Findings[0].Rule)
		}
	}
}

// r9Name is the start of the flag-name finding.
const r9Name = "Rust and Go flag variables may only be cleared"

// The round 9 tests of the old shell word reader (nested $( ) and
// backtick code, $'...' escapes, go test filters, cargo --config,
// bash -c strings, and heredoc bodies fed to a shell) were dropped
// with that reader. Under the pinned-run design (REQ-00-104) a script
// runs in an official run only after the owner pins it by hash, so
// the owner review is the authority for its commands. What stays is
// the simple flag-name rule below.

// TC-115 round 9: a flag name is found wherever it sits in a line:
// nested code, quotes, a heredoc body, or a reference.
func TestRound9FlagNameAnywhere(t *testing.T) {
	runRound9(t, []round9Case{
		{"a.sh", "x=$(echo \"$(RUSTFLAGS=-Aw cargo b)\")\n", r9Name},
		{"a.sh", "x=`RUSTDOCFLAGS=-Aw cargo doc`\n", r9Name},
		{"a.sh", "echo ${RUSTFLAGS}\n", r9Name},
		{"a.sh", "echo \"${RUSTFLAGS}\"\n", r9Name},
		{"a.sh", "cat <<EOF >> \"$GITHUB_ENV\"\n" +
			"RUSTC_WRAPPER=sccache\nEOF\n", r9Name},
		{"a.sh", "cat <<EOF\nx rustc+=1\nEOF\n", r9Name},
		{"a.sh", "CARGO_ENCODED_RUSTFLAGS=$'-D\\x1f-Aw' x\n", r9Name},
		{"a.sh", "export RUSTC_WRAPPER\n", r9Name},
		{"a.sh", "echo '--x=RUSTFLAGS=-Zx'\n", r9Name},
		{"a.sh", "MY_RUSTC=x\nRUSTC_X=1\nrustc <<x\n", ""},
		{"a.sh", "x=$(echo \"a\" `b` $(c) ${d} (e)); echo \"$x\"\n", ""},
		{"a.sh", "go test -run=^$ -bench=. ./...\n", ""},
		{"w.yml", "env:\n  RUSTFLAGS: \"*foo\"\n", r9Name},
		{"w.yml", "env:\n  RUSTFLAGS: -Dwarnings\n", r9Name},
		{"w.yml", "env:\n  RUSTFLAGS=\n", ""},
		{"w.yml", "lint: rustc::internal\n", ""},
		{"w.yml", "x: rustc :y\n", r9Name},
	})
}

// TC-115: TOML values. Dotted and quoted keys, inline tables,
// and arrays that hold ] in a string are read to the right key.
func TestRound9TOML(t *testing.T) {
	runRound9(t, []round9Case{
		{"Cargo.toml", "[alias]\nt = \"test -- -Zfoo\"\n", "nightly -Z"},
		{"Cargo.toml", "[alias]\nt = [\"test\", \"--\", \"--skip\"]\n",
			`"--skip"`},
		{".cargo/config.toml", "[target.x]\nrustflags = { a = \"-Zf\" }\n",
			"nightly -Z"},
		{"Cargo.toml", "[lints]\nrust = { \"dead_code\" . level = " +
			"\"allow\" }\n", `"lints.rust.dead_code.level"`},
		{"Cargo.toml", "[lints]\nrust = { 'dead_code'.level = \"warn\"," +
			" x = \"deny\" }\n", ""},
		{"Cargo.toml", "[lints]\nrust = { dead_code = [\"]\", \"a\"] }\n",
			`"lints.rust.dead_code"`},
		{"Cargo.toml", "[package]\nmeta = { a = [\"]\", \"x\"], b = 1 }\n",
			""},
		{"Cargo.toml", "[package]\nmeta = {}\n", ""},
		{"Cargo.toml", "[package]\nmeta = { a = 1, }\n", ""},
		{"Cargo.toml", "[package]\nx = { a = { b = 1 }, c = { d = 2 } }\n",
			""},
		{"Cargo.toml", "[package]\nmeta = { a = \"test\" x }\n",
			"cannot be read"},
		{"Cargo.toml", "[package]\nmeta = { a = \"nothing\" x }\n", ""},
		{"Cargo.toml", "[package]\nmeta = { a + 1 }\n", ""},
		{"Cargo.toml", "[lints]\nrust = { a + 1 }\n", "cannot be read"},
		{"Cargo.toml", "[lints]\nrust = { = 1 }\n", "cannot be read"},
		{"Cargo.toml", "[lints]\nrust = 1, 2\n", "cannot be read"},
		{"Cargo.toml", "[lib]\ntest = false\n", "switching tests off"},
		{"Cargo.toml", "[lib]\ndoctest = 0\n", "switching tests off"},
		{"Cargo.toml", "[lib]\ntest = true\n", ""},
		{"Cargo.toml", "[env]\nRUSTC_WRAPPER = \"x\"\n",
			"setting RUSTC_WRAPPER in [env]"},
		{".cargo/config.toml", "[env]\nTEST = false\n", ""},
		{"Cargo.toml", "[features]\ntest = []\n", ""},
		{"Cargo.toml", "[alias]\ntest = \"build\"\n", ""},
		{".cargo/config.toml", "build = { rustc = \"x\" }\n",
			"a rustc wrapper"},
		{".cargo/config.toml", "[build]\nRUSTC-WRAPPER = \"x\"\n",
			"a rustc wrapper"},
	})
}
