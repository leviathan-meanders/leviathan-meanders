// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"path/filepath"
	"testing"
)

// realSpecFiles lists every committed spec, so a new spec is covered at
// once and no file name is hard-coded.
func realSpecFiles(t *testing.T) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join("..", "..", "specs", "*.md"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("no spec files found")
	}
	out := make([]string, 0, len(files))
	for _, f := range files {
		out = append(out, "specs/"+filepath.Base(f))
	}
	return out
}

// TC-257, REQ-00-157: every committed spec passes the trace check.
func TestRealSpecsTrace(t *testing.T) {
	t.Parallel()
	for _, f := range realSpecFiles(t) {
		for _, b := range SpecTrace(readRepoFile(t, f)) {
			t.Errorf("%s:%d: %s", f, b.line, b.text)
		}
	}
}
