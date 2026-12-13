// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"go/build"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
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

func FuzzParseSlug(f *testing.F) {
	f.Add("https://github.com/owner/repo.git")
	f.Add("git@github.com:owner/repo.git")
	f.Add("https://github.com/owner/..")
	f.Add("https://github.com/-owner/repo")
	f.Add("https://github.com/o/" + strings.Repeat("r", maxURLBytes+5))
	f.Fuzz(func(t *testing.T, raw string) {
		slug, err := parseSlug(raw)
		if err != nil {
			return
		}
		parts := strings.Split(slug, "/")
		if len(raw) > maxURLBytes || len(parts) != 2 {
			t.Fatalf("bad slug %q from len %d", slug, len(raw))
		}
		for _, p := range parts {
			if p == "" || p == "." || p == ".." ||
				strings.HasPrefix(p, "-") {
				t.Fatalf("unsafe slug part %q in %q", p, slug)
			}
		}
	})
}

func FuzzParseFreezeJSON(f *testing.F) {
	f.Add([]byte(`[]`))
	f.Add([]byte(`null`))
	f.Add([]byte(`[{"databaseId":1,"headSha":"abc","status":"completed"}]`))
	f.Add([]byte(`[{"number":7,"title":"[CI] x","state":"OPEN"}]`))
	f.Add([]byte(`{"bad":`))
	f.Fuzz(func(t *testing.T, raw []byte) {
		if runs, err := parseFreezeRuns(raw); err == nil && runs == nil {
			t.Fatal("parseFreezeRuns returned nil slice without error")
		}
		issues, err := parseFreezeIssues(raw)
		if err == nil && (issues == nil || len(issues) >= 100) {
			t.Fatalf("bad issues result: %d", len(issues))
		}
	})
}

func FuzzClosingNumbers(f *testing.F) {
	f.Add("fix: x\n\nFixes #7\n", "o/r")
	f.Add("# Fixes #7\n# ------------------------ >8 -\nFixes #8\n", "o/r")
	f.Add("Closes o/r#12, https://github.com/o/r/issues/13\n", "o/r")
	f.Add("Fixes #0 #1234567890\n", "o/r")
	f.Fuzz(func(t *testing.T, msg, slug string) {
		_ = cutScissors(msg, "#")
		for _, n := range closingNumbers(msg, slug) {
			if n <= 0 {
				t.Fatalf("non-positive strict issue %d", n)
			}
		}
		for _, n := range broadClosingNumbers(msg, slug) {
			if n <= 0 {
				t.Fatalf("non-positive broad issue %d", n)
			}
		}
	})
}

func FuzzRedactAndFirstLine(f *testing.F) {
	f.Add("fatal: https://user:tok@github.com/o/r.git\nsecond line")
	f.Add(strings.Repeat("a", 239) + "é")
	f.Add(strings.Repeat("\x80", 250))
	f.Fuzz(func(t *testing.T, raw string) {
		_ = redactCreds(raw)
		got := firstLine(raw)
		if len(got) > 240 || strings.Contains(got, "\n") {
			t.Fatalf("bad firstLine len=%d", len(got))
		}
		if utf8.ValidString(raw) && !utf8.ValidString(got) {
			t.Fatalf("firstLine split UTF-8: %q", got)
		}
	})
}

func FuzzToolPathParsers(f *testing.F) {
	f.Add(`\\?\C:\repo\bin`, `C:\out`)
	f.Add(`\??\Volume{1}\repo`, `C:\out`)
	f.Add(`C:repo`, `C:\out`)
	f.Add(`\repo\bin`, `D:\out`)
	f.Add(`/usr/bin/git`, `/out`)
	f.Fuzz(func(t *testing.T, p, cur string) {
		_, _ = stripDevicePrefix(p)
		_, _, _, _ = anchorPath(p, cur, `\`, true)
		_, _, _, _ = anchorPath(p, cur, `/`, false)
		_ = splitPathParts(p, true)
		_ = splitPathParts(p, false)
		_, _ = parseNulPaths(p, 16)
	})
}

func FuzzParseFreezeAPIJSON(f *testing.F) {
	f.Add([]byte(`{"workflow_runs":[]}`))
	f.Add([]byte(`{"workflow_runs":null}`))
	f.Add([]byte(`[{"number":7,"title":"[CI] x","state":"open"}]`))
	f.Add([]byte(`[{"number":8,"state":"open","pull_request":{}}]`))
	f.Add([]byte(`null`))
	f.Fuzz(func(t *testing.T, raw []byte) {
		if runs, err := parseAPIRuns(raw); err == nil && runs == nil {
			t.Fatal("parseAPIRuns returned nil slice without error")
		}
		issues, err := parseAPIIssues(raw)
		if err == nil && (issues == nil || len(issues) >= 100) {
			t.Fatalf("bad API issues result: %d", len(issues))
		}
	})
}
