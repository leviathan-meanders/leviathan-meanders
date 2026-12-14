// SPDX-License-Identifier: Apache-2.0
package gate

import "testing"

// r7Case is one file the suppression check reads.
type r7Case struct {
	path, body string
}

// r7Tail is a real Cargo lint escape that a bypass tries to hide.
const r7Tail = "[lints.rust]\nunsafe_code = \"allow\"\n"

// r7BadToml lists the proven TOML bypasses from the last pre-flight.
func r7BadToml() []r7Case {
	return []r7Case{
		{"a/Cargo.toml", `x = '"""'` + "\n" + r7Tail},
		{"b/Cargo.toml", `description = "\"["` + "\n" + r7Tail},
		{"c/Cargo.toml", `keywords = ["\""]` + "\n" + r7Tail},
		{"d/Cargo.toml", `x = '''a"""'''` + "\n" + r7Tail},
		{"e/Cargo.toml", "[lints.rust]\n" +
			`unsafe_code = "\u0061llow"` + "\n"},
		{"f/Cargo.toml", `["lint\u0073".rust]` + "\nx = \"allow\"\n"},
		{"g/Cargo.toml", "[lints.rust]\nunsafe_code = \"\"\"\\\n" +
			"allow\"\"\"\n"},
		{"h/Cargo.toml", "[lints.rust]\ndead_code = \"\"\"\n" +
			"allow\"\"\"\n"},
		{"i/config.toml", "[build]\n" +
			`rustflags = ["\u002dAdead_code"]` + "\n"},
		{"j/config.toml", "[env]\n" +
			`CARGO_ENCODED_RUSTFLAGS = "-Dwarnings\u001f-Adead_code"` +
			"\n"},
		{"k/config.toml", "[alias]\ncl = \"clippy -- -A warnings\"\n"},
		{"l/config.toml", "[alias]\n" +
			`cl = ["clippy","--","-A","warnings"]` + "\n"},
		{"m/config.toml", "[build]\nrustflags = [\"@lint.args\"]\n"},
		{"n/Cargo.toml", "[lints] # note\nrust.x = \"allow\"\n"},
		{"o/Cargo.toml", "[lints.rust] # a = b\nx = \"allow\"\n"},
		{"p/Cargo.toml", "[\"lints\".rust]\nx = \"allow\"\n"},
		{"q/Cargo.toml", "lints = { rust = { x = \"allow\" } }\n"},
		{"r/Cargo.toml", "[lints.rust.x]\nlevel = \"allow\"\n"},
		{"s/Cargo.toml", "[lints.rust]\nx = \"expect\"\n"},
		{"t/Cargo.toml", "[lints.rust]\nx = \"Allow\"\n"},
		{"u/Cargo.toml", "[lints.rust]\nx = [\"allow\"]\n"},
		{"v/config.toml", "[build]\nrustflags = [\n  \"-D\",\n"},
	}
}

// r7BadOther lists the proven flag-name and Rust bypasses that the
// text check still refuses under the pinned-run design (REQ-00-104).
// Command-line cases such as `cargo clippy -- -A dead_code` in a
// script were dropped here: a script or workflow only runs in an
// official run once the owner pins it by hash, so the owner review of
// that pinned file is the authority for its command lines.
func r7BadOther() []r7Case {
	return []r7Case{
		{"b.sh", `export CARGO_ENCODED_RUSTFLAGS=` +
			`$'-Dwarnings\x1f-Adead_code'` + "\n"},
		{"c.sh", "RUSTFLAGS=-Awarnings cargo build\n"},
		{"a.yml", "env:\n  CARGO_ENCODED_RUSTFLAGS: " +
			`"-Dwarnings\x1f-Adead_code"` + "\n"},
		{"c.yml", "env:\n  RUSTFLAGS:\n    -D warnings\n" +
			"    -A unused\n"},
		{"d.yml", "env:\n  RUSTFLAGS: \"-D warnings\n" +
			"    -A unused\"\n"},
		{"e.yml", "x: &f -A warnings\nenv:\n  RUSTFLAGS: *f\n"},
		{"f.yml", "env:\n  RUSTFLAGS: " + `"\x2DAwarnings"` + "\n"},
		{"a.rs", "#[r#allow(unused)]\nfn f() {}\n"},
		{"b.rs", "#[cfg(any())]\n#[test]\nfn t() {}\n"},
		{"c.rs", "#[cfg(not(all()))]\nfn f() {}\n"},
	}
}

// r7BadInventedToml lists new TOML bypass attempts.
func r7BadInventedToml() []r7Case {
	return []r7Case{
		{"x1/config.toml", "[env]\nCARGO_ENCODED_RUSTFLAGS = " +
			"\"-Dwarnings\x1f-Adead_code\"\n"},
		{"x2/Cargo.toml", "[workspace.lints.rust]\n" +
			"unsafe_code = \"allow\"\n"},
		{"x3/config.toml", "[target.x86_64-unknown-linux-gnu]\n" +
			"rustflags = [\"--cap-lints\", \"allow\"]\n"},
		{"x4/config.toml", "[build]\nRUSTFLAGS = [\"-A\", \"x\"]\n"},
		{"x5/config.toml", "[build]\n" +
			"rustdocflags = [\"-Arustdoc::all\"]\n"},
		{"x6/Cargo.toml", "lints.rust.x = \"allow\"\n"},
		{"x7/Cargo.toml", "[lints.clippy]\n" +
			"all = { level = \"allow\", priority = -1 }\n"},
		{"x8/Cargo.toml", "[lints.rust]\nx = { level = \"expect\" }\n"},
		{"x9/Cargo.toml", "[lints.rust]\nx = 'allow'\n"},
		{"y1/Cargo.toml", "[lints.rust]\nx = \"\"\n"},
		{"y2/config.toml", "[build]\nrustflags = \"--allow=warnings\"\n"},
		{"y3/Cargo.toml", "x = ]\n"},
		{"y4/config.toml", "[alias]\nc = \"clippy --cap-lints allow\"\n"},
		{"y5/config.toml", "[target.'cfg(all())']\n" +
			"rustflags = [\"-A\", \"warnings\"]\n"},
		{"y6/Cargo.toml", "[workspace.lints.clippy]\n" +
			"pedantic = { level = \"allow\" }\n"},
		{"y7/Cargo.toml", "[lints.rust]\nx = 1\n"},
		{"y8/config.toml", "[build]\n" +
			"build.rustflags = [\"-A\", \"warnings\"]\n"},
		{"y9/Cargo.toml", "[lints.rust]\nx = { level = 'Warn ' }\n"},
	}
}

// r7BadInventedOther lists new flag-name and Rust bypass attempts.
// Plain command-line cases were dropped for the reason given above
// r7BadOther. Setting a flags variable to any value, even a strict
// one, and a comment that names one are now refused too.
func r7BadInventedOther() []r7Case {
	return []r7Case{
		{"s3.sh", "export RUSTFLAGS='-A warnings'\n"},
		{"s12.sh", "RUSTFLAGS=\"$RUSTFLAGS -Dwarnings\" cargo build\n"},
		{"s13.bash", "export GOFLAGS=-skip=TestX\n"},
		{"w1.yml", "env:\n  RUSTDOCFLAGS: '-A rustdoc::all'\n"},
		{"w4.yaml", "env:\n  RUSTFLAGS: " + `"-Awarnings"` + "\n"},
		{"w5.yml", "env:\n  RUSTFLAGS: >\n    -D warnings\n" +
			"    -A unused\n"},
		{"w6.yml", "env:\n  RUSTFLAGS: -D warnings,-A unused\n"},
		{"w7.yml", "env:\n  RUSTFLAGS: '-D warnings\n" +
			"    -A unused'\n"},
		{"w8.yml", "# rustflags: use -A sparingly\non: push\n"},
		{"w9.yml", "env:\n  RUSTFLAGS: \"-D warnings\"\n"},
		{"r1.rs", "#![allow(dead_code)]\n"},
		{"r2.rs", "#[cfg(false)]\nfn f() {}\n"},
		{"r3.rs", "#[expect(unused)]\nfn f() {}\n"},
	}
}

// r7GoodToml lists TOML files that must pass.
func r7GoodToml() []r7Case {
	return []r7Case{
		{".cargo/config.toml", "# rustflags = -A\n[build]\njobs = 2\n"},
		{"a/Cargo.toml", "[lints.clippy]\nx = { level = \"deny\", " +
			"reason = \"never 'allow' it\" }\n"},
		{"b/Cargo.toml", "[lints.rust]\nunexpected_cfgs = " +
			"{ level = \"warn\", check-cfg = " +
			`['cfg(x, values("allow"))'] }` + "\n"},
		{"c/Cargo.toml", "[lints]\nworkspace = true\n"},
		{"deny.toml", "[licenses]\nallow = [\"MIT\"]\n" +
			"[bans]\nmultiple-versions = \"allow\"\n"},
		{"d/config.toml", "[build]\n" +
			"rustflags = [\"-C\", \"link-arg=-all\"]\n"},
		{"e/Cargo.toml", "[package]\nname = \"x\"\n" +
			"version = \"0.1.0\"\nedition = \"2021\"\n\n" +
			"[dependencies]\n" +
			"serde = { version = \"1\", features = [\"derive\"] }\n\n" +
			"[lints.rust]\nunsafe_code = \"forbid\"\n"},
		{"f/Cargo.toml", "[workspace.lints.rust]\n" +
			"unsafe_code = \"forbid\"\nmissing_docs = \"warn\"\n" +
			"[workspace.lints.clippy]\n" +
			"all = { level = \"deny\", priority = -1 }\n"},
	}
}

// r7GoodOther lists shell, YAML, and Rust files that must pass. The
// cleared flag variables are the only flag names a script may hold.
func r7GoodOther() []r7Case {
	return []r7Case{
		{"a.sh", "cargo clippy --fix --allow-dirty --allow-staged\n"},
		{"b.sh", "cargo package --allow-dirty\n"},
		{"c.sh", "cargo publish --dry-run --allow-no-vcs\n"},
		{"d.sh", "git add -A\n"},
		{"e.sh", "grep -A 3 x f\n"},
		{"f.sh", "export GOFLAGS=\nunset RUSTFLAGS RUSTDOCFLAGS\n" +
			"  RUSTC_WRAPPER=\n"},
		{"scripts/hooks/pre-commit.sh", "#!/bin/sh\n" +
			"cargo clippy -- -D warnings\n"},
		{".github/workflows/ci.yml", r7GoodWorkflow},
		{"a.rs", "#[cfg(test)]\nmod t {}\nfn allow_list() {}\n"},
	}
}

// r7GoodWorkflow is a normal CI workflow with a run block.
const r7GoodWorkflow = "name: ci\non: push\njobs:\n  t:\n" +
	"    runs-on: ubuntu-24.04\n    steps:\n" +
	"      - uses: actions/checkout@" +
	"0123456789abcdef0123456789abcdef01234567\n" +
	"      - uses: actions/cache@" +
	"89abcdef0123456789abcdef0123456789abcdef\n" +
	"        with:\n" +
	"          key: cargo-${{ hashFiles('**/Cargo.lock') }}\n" +
	"      - run: |\n" +
	"          cargo clippy -- -D warnings\n" +
	"          git add -A\n"

// TC-115 round 7: every proven and invented bypass fails closed.
func TestRound7SuppressionBypassesFail(t *testing.T) {
	sets := [][]r7Case{r7BadToml(), r7BadOther(),
		r7BadInventedToml(), r7BadInventedOther()}
	n := 0
	for _, set := range sets {
		for _, c := range set {
			n++
			if r := checkSup(c.path, c.body); r.OK() {
				t.Errorf("BAD %s %q: expected FAIL, got PASS",
					c.path, c.body)
			}
		}
	}
	if n < 60 {
		t.Fatalf("only %d bad cases", n)
	}
}

// TC-115 round 7: normal config, scripts, and code still pass.
func TestRound7SuppressionGoodInputsPass(t *testing.T) {
	for _, set := range [][]r7Case{r7GoodToml(), r7GoodOther()} {
		for _, c := range set {
			if r := checkSup(c.path, c.body); !r.OK() {
				t.Errorf("GOOD %s %q: expected PASS, got %+v",
					c.path, c.body, r.Findings)
			}
		}
	}
}
