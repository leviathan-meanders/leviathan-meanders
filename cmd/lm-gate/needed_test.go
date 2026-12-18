// SPDX-License-Identifier: Apache-2.0
package main

import (
	"strings"
	"testing"
)

func TestNeededCommand(t *testing.T) {
	dir := t.TempDir()
	writeScope(t, dir, "docs/guide.md", "# guide\n")
	gitScope(t, dir, "init", "-q")
	gitScope(t, dir, "add", "-A")

	out, code := captureStdout(t, func() int {
		return run([]string{"--root", dir, "needed"})
	})
	if code != 0 {
		t.Fatalf("needed exit %d: %s", code, out)
	}
	for _, want := range []string{
		"code-review | canary | strong | core canary",
		"documentation | all | fast | domain path changed",
		"google-standards | pin | pin | pinned builder skill",
		"spec-depth-review | canary | strong | core canary",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("needed output missing %q\n%s", want, out)
		}
	}
	if strings.Contains(out, "xenforo-connector-review") ||
		strings.Contains(out, "wordpress-connector-review") {
		t.Fatalf("docs change unexpectedly needed CMS reviewer\n%s",
			out)
	}
}

func TestNeededCommandPathsAndErrors(t *testing.T) {
	dir := t.TempDir()
	writeScope(t, dir, "docs/guide.md", "# guide\n")
	gitScope(t, dir, "init", "-q")
	gitScope(t, dir, "add", "-A")

	fullOut, fullCode := captureStdout(t, func() int {
		return run([]string{"--root", dir, "needed", "--full"})
	})
	if fullCode != 0 ||
		!strings.Contains(fullOut, "xenforo-connector-review") ||
		!strings.Contains(fullOut, "wordpress-connector-review") ||
		!strings.Contains(fullOut, "spec-depth-review | canary | "+
			"strong | full sweep (all 52 skills)") {
		t.Fatalf("needed --full code=%d\n%s", fullCode, fullOut)
	}

	pathOut, pathCode := captureStdout(t, func() int {
		return run([]string{"--root", dir, "needed", "--paths"})
	})
	if pathCode != 0 ||
		!strings.Contains(pathOut, "code-review\t*\n") ||
		!strings.Contains(pathOut, "documentation\tdocs/guide.md\n") ||
		!strings.Contains(pathOut,
			"spec-depth-review\tdocs/guide.md\n") ||
		strings.Contains(pathOut, "spec-depth-review\t*\n") ||
		strings.Contains(pathOut, "google-standards") {
		t.Fatalf("needed --paths code=%d\n%s", pathCode, pathOut)
	}
	for _, bad := range [][]string{{"--bogus"}, {"--paths", "--paths"},
		{"--full", "--full"}} {
		args := append([]string{"--root", dir, "needed"}, bad...)
		if badCode := run(args); badCode != 64 {
			t.Fatalf("%v exit=%d, want 64", bad, badCode)
		}
	}
	if errCode := run([]string{"--root", t.TempDir(),
		"needed"}); errCode != 1 {
		t.Fatalf("non-repo exit=%d, want 1", errCode)
	}
}
