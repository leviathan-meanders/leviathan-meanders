// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"bytes"
	"go/build/constraint"
	"path"
	"regexp"
	"strings"
)

// The pinned official go test -json run is the authority on skipped
// Go tests (ReadGoTestJSON). These text rules are an early warning
// for the forms that hide a test without any skip event: a build
// constraint, an odd platform file name, or a TestMain that never
// runs the tests.

// goBuildLine finds a build constraint line.
var goBuildLine = regexp.MustCompile(
	`(?m)^[ \t]*//[ \t]*(go:build|\+build)\b`)

// goIntegrationLine is the one allowed constraint: the heavy job
// runs these tests with go test -tags=integration (spec 00 3.4.1).
var goIntegrationLine = regexp.MustCompile(
	`^//go:build integration$`)

// goDocPackage finds a package documentation clause, which go/build
// skips without a word.
var goDocPackage = regexp.MustCompile(
	`(?m)^[ \t]*package[ \t]+documentation\b`)

// goTestMainAny finds any TestMain declaration.
var goTestMainAny = regexp.MustCompile(
	`(?m)^func[ \t]+TestMain[ \t]*\(`)

// goTestMain finds a TestMain and names its *testing.M parameter.
var goTestMain = regexp.MustCompile(
	cat(`(?m)^func[ \t]+TestMain[ \t]*\([ \t]*([A-Za-z_][A-Za-z0-9_]*)`,
		`[ \t]+\*[ \t]*testing\.M[ \t]*\)`))

// goFuncEnd finds the closing brace of a gofmt top-level function.
var goFuncEnd = regexp.MustCompile(`(?m)^}`)

var (
	goBuildMsg = cat("a build constraint on a test file can hide its tests ",
		"from the official run")
	goBuildFix = cat("remove the //go:build line (only //go:build ",
		"integration is allowed); use a _windows_test.go or ",
		"_linux_test.go name for a platform test")
	goPlatformMsg = cat("a test file named for a platform the official ",
		"runs never use hides its tests")
	goPlatformFix = cat("name it _windows_test.go, _linux_test.go, or ",
		"drop the platform suffix")
	goForgedMsg = "a test file must not print go test result lines"
	goForgedFix = cat("remove the === RUN / --- PASS text and the \\x16 ",
		"byte; let go test report results")
	goIntegOSMsg = "integration tests run only on Linux"
	goIntegOSFix = cat("drop the platform word from the file name, or ",
		"use _linux_test.go")
	goDocPkgMsg = cat("Go never builds a file in package documentation, ",
		"so its tests never run")
	goDocPkgFix   = "use the package name of the folder"
	goTestMainMsg = "a TestMain must take m *testing.M and call m.Run()"
	goTestMainFix = "call m.Run() in TestMain and return its code"
)

// goPlatformOK lists the file-name platforms the official runs use.
var goPlatformOK = map[string]bool{
	"windows": true, "linux": true, "amd64": true,
}

// goOSWords and goArchWords list every Go GOOS and GOARCH file-name
// word; goPlatformWords holds both.
var (
	goOSWords       = map[string]bool{}
	goArchWords     = map[string]bool{}
	goPlatformWords = map[string]bool{}
)

func init() {
	for _, w := range strings.Fields(cat("aix android darwin dragonfly ",
		"freebsd hurd illumos ios js linux nacl netbsd openbsd plan9 ",
		"solaris wasip1 windows zos")) {
		goOSWords[w] = true
		goPlatformWords[w] = true
	}
	for _, w := range strings.Fields(cat("386 amd64 amd64p32 arm armbe ",
		"arm64 arm64be loong64 mips mipsle mips64 mips64le mips64p32 ",
		"mips64p32le ppc ppc64 ppc64le riscv riscv64 s390 s390x ",
		"sparc sparc64 wasm")) {
		goArchWords[w] = true
		goPlatformWords[w] = true
	}
}

// goTestFileFinding checks a *_test.go file. It returns the line
// and the rule, or zero when the file passes.
func goTestFileFinding(p string, src []byte) (int, string, string) {
	if goBadPlatformName(p) {
		return 1, goPlatformMsg, goPlatformFix
	}
	if at := goDocPackage.FindIndex(src); at != nil {
		return lineAt(src, at[0]), goDocPkgMsg, goDocPkgFix
	}
	if at := goForgedAt(src); at >= 0 {
		return lineAt(src, at), goForgedMsg, goForgedFix
	}
	if n, msg, fix := goBuildFinding(p, src); msg != "" {
		return n, msg, fix
	}
	return goTestMainFinding(src)
}

// goBadPlatformName reports a Go file whose name limits it to a
// platform outside goPlatformOK. It reads the name the way go/build
// does: cut at the first dot, keep the text from the first "_", drop
// a final "test", then look at the last word, or the last two words
// when they are an OS and an architecture.
func goBadPlatformName(p string) bool {
	name, _, _ := strings.Cut(path.Base(p), ".")
	i := strings.Index(name, "_")
	if i < 0 {
		return false
	}
	parts := strings.Split(name[i:], "_")
	if n := len(parts); parts[n-1] == "test" {
		parts = parts[:n-1]
	}
	n := len(parts)
	if n >= 2 && goOSWords[parts[n-2]] && goArchWords[parts[n-1]] {
		return !goPlatformOK[parts[n-2]] || !goPlatformOK[parts[n-1]]
	}
	if n >= 1 && goPlatformWords[parts[n-1]] {
		return !goPlatformOK[parts[n-1]]
	}
	return false
}

// goBuildFinding refuses every build constraint line except exactly
// //go:build integration. A line counts when the hand pattern sees it
// or when go/build/constraint does (it trims any Unicode space, such
// as "//\f+build").
func goBuildFinding(p string, src []byte) (int, string, string) {
	n := 0
	for _, line := range strings.Split(string(src), "\n") {
		n++
		bare := strings.TrimLeft(line, " \t")
		if !goBuildLine.MatchString(line) &&
			!constraint.IsGoBuild(bare) &&
			!constraint.IsPlusBuild(bare) {
			continue
		}
		if !goIntegrationLine.MatchString(line) {
			return n, goBuildMsg, goBuildFix
		}
		if goNameHasOS(p, "windows") {
			return n, goIntegOSMsg, goIntegOSFix
		}
	}
	return 0, "", ""
}

// goForgedWords are go test result lines and the test2json framing
// byte, raw or escaped; a test that prints them can forge results.
var goForgedWords = []string{"\x16", `\x16`, `\026`, `\u0016`,
	"=== RUN", "--- PASS", "--- FAIL", "--- SKIP"}

// goForgedAt returns the offset of the first forged result text, or
// -1.
func goForgedAt(src []byte) int {
	first := -1
	for _, w := range goForgedWords {
		if i := bytes.Index(src, []byte(w)); i >= 0 &&
			(first < 0 || i < first) {
			first = i
		}
	}
	return first
}

// goNameHasOS reports whether a Go file name names the OS word in
// its go/build platform suffix.
func goNameHasOS(p, os string) bool {
	name, _, _ := strings.Cut(path.Base(p), ".")
	parts := strings.Split(strings.TrimSuffix(name, "_test"), "_")
	n := len(parts)
	if n >= 2 && parts[n-1] == os {
		return true
	}
	return n >= 3 && parts[n-2] == os && goArchWords[parts[n-1]]
}

// goTestMainFinding refuses a TestMain whose body never calls Run on
// its *testing.M parameter.
func goTestMainFinding(src []byte) (int, string, string) {
	at := goTestMainAny.FindIndex(src)
	if at == nil {
		return 0, "", ""
	}
	line := lineAt(src, at[0])
	m := goTestMain.FindSubmatchIndex(src)
	if m == nil || m[0] != at[0] {
		return line, goTestMainMsg, goTestMainFix
	}
	name := string(src[m[2]:m[3]])
	body := src[m[1]:]
	if end := goFuncEnd.FindIndex(body); end != nil {
		body = body[:end[0]]
	}
	if name == "_" || !strings.Contains(string(body), name+".Run(") {
		return line, goTestMainMsg, goTestMainFix
	}
	return 0, "", ""
}
