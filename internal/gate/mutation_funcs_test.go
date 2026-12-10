// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"strings"
	"testing"
)

// goFuncOfLines returns a Go file whose one function starts on line 3
// and is exactly n lines long.
func goFuncOfLines(n int) string {
	return "package p\n\nfunc f() {\n" +
		strings.Repeat("\t_ = 1\n", n-2) + "}\n"
}

// shFuncOfLines returns a Bash file whose one function starts on line
// 3 and is exactly n lines long.
func shFuncOfLines(n int) string {
	return "#!/usr/bin/env bash\n# x\nf() {\n" +
		strings.Repeat("  echo a\n", n-2) + "}\n"
}

func funcReport(p, body string) *Report {
	r := &Report{}
	CheckFunctions(Entry{Path: p, Content: []byte(body)}, r)
	return r
}

// TC-09: a 60-line Go function passes; a 61-line one is blocked with
// its exact length and start line.
func TestMutationFuncsGoLimit(t *testing.T) {
	if r := funcReport("a.go", goFuncOfLines(60)); !r.OK() {
		t.Fatalf("60 lines must pass: %v", r.Findings)
	}
	r := funcReport("a.go", goFuncOfLines(61))
	if len(r.Findings) != 1 {
		t.Fatalf("61 lines must fail once: %v", r.Findings)
	}
	f := r.Findings[0]
	if f.Line != 3 || f.Rule != "function is 61 lines; limit is 60" {
		t.Fatalf("wrong finding: %+v", f)
	}
}

// TC-09: a 60-line Bash function passes; a 61-line one is blocked at
// its start line.
func TestMutationFuncsShellLimit(t *testing.T) {
	if r := funcReport("a.sh", shFuncOfLines(60)); !r.OK() {
		t.Fatalf("60 lines must pass: %v", r.Findings)
	}
	r := funcReport("a.sh", shFuncOfLines(61))
	if len(r.Findings) != 1 || r.Findings[0].Line != 3 {
		t.Fatalf("61 lines must fail at line 3: %v", r.Findings)
	}
}

// TC-09: closing braces outside any function are not counted, so a
// long file with a short function at its end passes.
func TestMutationFuncsShellNoStart(t *testing.T) {
	body := "#!/usr/bin/env bash\n" +
		strings.Repeat("echo a\n", 70) + "f() {\n  echo b\n}\n"
	if r := funcReport("a.sh", body); !r.OK() {
		t.Fatalf("short function must pass: %v", r.Findings)
	}
}

// TC-09: a brace inside a heredoc does not close the function, so the
// function still counts as longer than 60 lines.
func TestMutationFuncsShellHeredoc(t *testing.T) {
	body := "#!/usr/bin/env bash\n# x\nf() {\n  cat <<EOF\na\n}\nEOF\n" +
		strings.Repeat("  echo a\n", 60) + "}\n"
	r := funcReport("a.sh", body)
	if len(r.Findings) != 1 || r.Findings[0].Line != 3 {
		t.Fatalf("heredoc brace must be ignored: %v", r.Findings)
	}
}

// TC-09: braces inside quotes are ignored, and only a backslash starts
// an escape inside quotes.
func TestMutationFuncsBraceDelta(t *testing.T) {
	cases := map[string][2]int{
		`"a" {`:      {1, 0},
		`echo "a" }`: {-1, 1},
		`"\"{" {`:    {1, 0},
	}
	for in, want := range cases {
		d, c := braceDelta(in)
		if d != want[0] || c != want[1] {
			t.Fatalf("braceDelta(%q) = %d, %d; want %v", in, d, c,
				want)
		}
	}
}

// TC-09: a heredoc marker at the start of the line is found, and a
// marker split off by white space reads as empty.
func TestMutationFuncsHeredocStart(t *testing.T) {
	cases := map[string]string{
		"<<EOF":       "EOF",
		"cat <<- EOF": "",
		"cat <<X ;":   "X",
		"echo a":      "",
	}
	for in, want := range cases {
		if got := heredocStart(in); got != want {
			t.Fatalf("heredocStart(%q) = %q; want %q", in, got, want)
		}
	}
}

// TC-65: a three-byte "H x" record is a plain tracked file.
func TestMutationFuncsHiddenFlag(t *testing.T) {
	if name, hidden := hiddenFlag("H x"); name != "x" || hidden {
		t.Fatalf("got %q %v", name, hidden)
	}
	if name, hidden := hiddenFlag("h x"); name != "x" || !hidden {
		t.Fatalf("got %q %v", name, hidden)
	}
}

// TC-65: a hidden flag on a gate file is reported at that file's own
// path, not at scripts/gate.sh.
func TestMutationFuncsGateFilesHiddenName(t *testing.T) {
	dir := buildFixture(t)
	runGit(t, dir, "update-index", "--assume-unchanged",
		"internal/gate/policy.go")
	r := &Report{}
	CheckGateFiles(dir, r)
	if len(r.Findings) != 1 ||
		r.Findings[0].Path != "internal/gate/policy.go" {
		t.Fatalf("want the hidden file path: %v", r.Findings)
	}
}

// TC-15: with a deny-list loaded, a path naming a private entry is
// sensitive and a plain path is not.
func TestMutationFuncsCheckSensitive(t *testing.T) {
	dir := buildFixture(t)
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	r := &Report{}
	Check(dir, idx, r, Options{})
	if r.Sensitive == nil {
		t.Fatal("Sensitive must be set")
	}
	if !r.Sensitive("docs/private.example.md") {
		t.Fatal("a deny-list name must be sensitive")
	}
	if r.Sensitive("docs/plain.md") {
		t.Fatal("a plain path must not be sensitive")
	}
}

// TC-115: a statement with an empty key before = is still read, so an
// allow level under [lints.rust] is refused.
func TestMutationFuncsTOMLEmptyKey(t *testing.T) {
	f := tomlSuppressed("Cargo.toml",
		[]byte("[lints.rust]\n= \"allow\"\n"))
	if f.Line != 2 {
		t.Fatalf("empty key must be read: %+v", f)
	}
}

// TC-115: a two-byte quoted key segment loses its quotes.
func TestMutationFuncsTOMLKeyQuotes(t *testing.T) {
	got := tomlKey(`""`)
	if len(got) != 1 || got[0] != "" {
		t.Fatalf("tomlKey = %q", got)
	}
	got = tomlKey(`'a' . b`)
	if len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatalf("tomlKey = %q", got)
	}
}

// TC-115: an unreadable rustflags value with no banned flag is still
// refused as a value that cannot be read.
func TestMutationFuncsTOMLFlagUnreadable(t *testing.T) {
	f := tomlSuppressed(".cargo/config.toml",
		[]byte("[build]\nrustflags = x y\n"))
	if f.Line != 2 ||
		f.Rule != "a Cargo value cannot be read; write it plainly" {
		t.Fatalf("unreadable flags must fail: %+v", f)
	}
}

// TC-115: an = after a closed quoted string is found at its index.
func TestMutationFuncsIndexOutsideQuotes(t *testing.T) {
	if got := indexOutsideQuotes(`"a"=`, '='); got != 3 {
		t.Fatalf("index = %d; want 3", got)
	}
	if got := indexOutsideQuotes(`"=a"`, '='); got != -1 {
		t.Fatalf("index = %d; want -1", got)
	}
}

// TC-56: a 240-byte path is allowed; a 241-byte path is refused.
func TestMutationFuncsBadPathLength(t *testing.T) {
	p := "x/" + strings.Repeat("a", 238)
	if len(p) != 240 || badPath(p) {
		t.Fatalf("a 240-byte path must pass")
	}
	if !badPath(p + "a") {
		t.Fatal("a 241-byte path must fail")
	}
}

// TC-57: a code file exactly at the size limit passes; one byte more
// is blocked.
func TestMutationFuncsSizeLimit(t *testing.T) {
	r := &Report{}
	CheckSize(Entry{Path: "a.go", Size: maxCodeBytes}, r)
	if !r.OK() {
		t.Fatalf("at the limit must pass: %v", r.Findings)
	}
	CheckSize(Entry{Path: "a.go", Size: maxCodeBytes + 1}, r)
	if r.OK() {
		t.Fatal("over the limit must fail")
	}
}
