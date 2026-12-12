// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"go/build"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func FuzzParseRaw(f *testing.F) {
	f.Add(":100644 100644 a b M\x00a\x00")
	f.Add(":000000 100644 a b A\x00specs/01-x.md\x00")
	f.Fuzz(func(t *testing.T, raw string) {
		_, _ = parseRaw(raw)
	})
}

func FuzzParseSpec(f *testing.F) {
	f.Add(goodSpec)
	f.Add("## 4. TEST CASES\n```\n## 6. BDD scenarios\n```\n")
	f.Fuzz(func(t *testing.T, body string) {
		_ = parseSpec([]byte(body))
	})
}

// The readers of untrusted repository text must never panic. The
// heavy job fuzzes every Fuzz target in this package.

func FuzzTOMLSuppressed(f *testing.F) {
	f.Add("Cargo.toml", "[lints.rust]\nunused = \"deny\"\n")
	f.Add(".cargo/config.toml", "[build]\nrustflags = [\"-A\", \"x\"]\n")
	f.Fuzz(func(t *testing.T, name, body string) {
		_ = tomlSuppressed(name, []byte(body))
	})
}

func FuzzRustFinding(f *testing.F) {
	f.Add("#[allow(dead_code)]\nfn x() {}\n")
	f.Add("let s = r#\"#[allow]\"#; // x\n")
	f.Fuzz(func(t *testing.T, src string) {
		_, _ = rustFinding(src)
	})
}

func FuzzFlagNameFinding(f *testing.F) {
	f.Add("RUSTFLAGS=-Awarnings cargo test\n")
	f.Add("export RUSTC_WRAPPER=\n")
	f.Fuzz(func(t *testing.T, src string) {
		_ = flagNameFinding(src)
	})
}

func FuzzGoTestFileFinding(f *testing.F) {
	f.Add("a_test.go", "//go:build integration\n\npackage a\n")
	f.Add("a_darwin.b_test.go", "func TestMain(m *testing.M) {}\n")
	f.Fuzz(func(t *testing.T, p, src string) {
		_, _, _ = goTestFileFinding(p, []byte(src))
	})
}

func FuzzReadGoTestJSON(f *testing.F) {
	f.Add(`{"Action":"run","Package":"a","Test":"T"}` + "\n" +
		`{"Action":"pass","Package":"a"}` + "\n")
	f.Add(`{"ImportPath":"q [q.test]","Action":"build-fail"}` + "\n")
	f.Fuzz(func(t *testing.T, s string) {
		run, err := ReadGoTestJSON(strings.NewReader(s))
		if err == nil {
			GoTestVerdict(run, &Report{})
		}
	})
}

func FuzzFileImports(f *testing.F) {
	f.Add("package a\n")
	f.Add("package a\nimport \"fmt\"\nvar _ = fmt.Sprint\n")
	f.Add("package a\nimport (\n\"x\" \"example.com/mod/a\"\n)\n")
	f.Add("package a\nimport \"unclosed\n")
	f.Fuzz(func(t *testing.T, src string) {
		if len(src) > 100000 {
			return
		}
		dir := t.TempDir()
		p := filepath.Join(dir, "a.go")
		if err := os.WriteFile(p, []byte(src), 0600); err != nil {
			t.Fatal(err)
		}
		_, _ = fileImports(dir, "a.go", "example.com/mod")
	})
}

func FuzzGoFileTests(f *testing.F) {
	f.Add("package a\nfunc TestX(t *testing.T) {}\n")
	f.Add("package a\nfunc FuzzY(f *testing.F) {}\n")
	f.Add("package a\nfunc TestX(t *testing.T) { _ = \"unclosed\n")
	f.Fuzz(func(t *testing.T, src string) {
		if len(src) > 100000 {
			return
		}
		dir := t.TempDir()
		p := filepath.Join(dir, "a_test.go")
		if err := os.WriteFile(p, []byte(src), 0600); err != nil {
			t.Fatal(err)
		}
		ctx := build.Default
		_, _ = goFileTests(&ctx, dir, "a_test.go")
	})
}
