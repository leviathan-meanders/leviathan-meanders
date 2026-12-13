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
		"documentation | all | fast | documentation change",
		"google-standards | pin | pin | pinned builder skill",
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

	fullOut, fullCode := captureStdout(t, func() int {
		return run([]string{"--root", dir, "needed", "--full"})
	})
	if fullCode != 0 ||
		!strings.Contains(fullOut, "xenforo-connector-review") ||
		!strings.Contains(fullOut, "wordpress-connector-review") {
		t.Fatalf("needed --full code=%d\n%s", fullCode, fullOut)
	}

	if badCode := run([]string{"--root", dir, "needed",
		"--bogus"}); badCode != 64 {
		t.Fatalf("bad flag exit=%d, want 64", badCode)
	}
	if errCode := run([]string{"--root", t.TempDir(),
		"needed"}); errCode != 1 {
		t.Fatalf("non-repo exit=%d, want 1", errCode)
	}
}
