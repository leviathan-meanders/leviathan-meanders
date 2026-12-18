// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const stubGateMain = "package main\n\n" +
	"import (\n\t\"fmt\"\n\t\"os\"\n)\n\nfunc main() {\n" +
	"\tif len(os.Args) > 1 && os.Args[len(os.Args)-1] == " +
	"\"needed\" {\n\t\tfmt.Println(\"stub-needed-skills\")\n" +
	"\t\treturn\n\t}\n" +
	"\tif len(os.Args) > 1 && os.Args[len(os.Args)-1] == " +
	"\"--paths\" {\n\t\tfmt.Println(\"stub-needed-paths\")\n" +
	"\t\treturn\n\t}\n\tfmt.Println(\"" +
	stubToken + "\")\n}\n"

const missingSpecTarScript = "#!/bin/bash\n" +
	"set -euo pipefail\n" +
	"cat >/dev/null\n" +
	"dest=\"\"\n" +
	"while [ \"$#\" -gt 0 ]; do\n" +
	"  if [ \"$1\" = \"-C\" ] && [ \"$#\" -ge 2 ]; then\n" +
	"    shift\n" +
	"    dest=\"$1\"\n" +
	"  fi\n" +
	"  shift\n" +
	"done\n" +
	"[ -n \"$dest\" ] || exit 1\n" +
	"mkdir -p \"$dest/specs\"\n" +
	"printf 'package a\\n' > \"$dest/a.go\"\n" +
	"printf '# Spec 01\\n' > \"$dest/specs/01-other.md\"\n" +
	"if [ \"${TAR_MODE:-}\" = \"dir\" ]; then\n" +
	"  mkdir -p \"$dest/specs/00-gates.md\"\n" +
	"fi\n"

// REQ-00-133: specs-files.txt preserves mixed-case tracked SPECS/ paths
// and checks the extracted file under files/.
func TestReviewPackMixedCaseSpecsManifest(t *testing.T) {
	t.Parallel()
	dir, tree := reviewPackRepoWithSpecs(t, map[string]string{
		"SPECS/02-Sample.md": "# Sample\n",
	})
	runPack(t, dir)
	packDir := filepath.Join(dir, ".cache", "review-pack-"+tree[:8])
	got := packRead(t, packDir, "specs-files.txt")
	if !strings.Contains(got, "SPECS/02-Sample.md\n") {
		t.Fatalf("specs-files.txt = %q, want SPECS/02-Sample.md", got)
	}
	specPath := filepath.Join(packDir, "files", "SPECS", "02-Sample.md")
	if _, err := os.Stat(specPath); err != nil {
		t.Fatalf("missing extracted spec %s: %v", specPath, err)
	}
}

// REQ-00-133: review-pack fails closed if tar omits a tracked spec or
// extracts a non-regular directory in its place.
func TestReviewPackMissingExtractedSpecFails(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		mode string
	}{
		{name: "omitted", mode: "omit"},
		{name: "non_regular_dir", mode: "dir"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			checkMissingExtractedSpec(t, tc.name, tc.mode)
		})
	}
}

// checkMissingExtractedSpec runs review-pack with a stub tar script.
func checkMissingExtractedSpec(t *testing.T, name, mode string) {
	t.Helper()
	dir, tree := reviewPackRepo(t)
	binDir := filepath.Join(t.TempDir(), "bin")
	writeExec(t, filepath.Join(binDir, "tar"), missingSpecTarScript)
	cmd := exec.Command(gitBash(t), repoScript(t, "review-pack.sh"),
		"tier1.txt", "tier2.txt")
	cmd.Dir = dir
	pathEnv := "PATH=" + binDir + string(os.PathListSeparator) +
		os.Getenv("PATH")
	cmd.Env = append(heavyFreeEnv(), pathEnv, "TAR_MODE="+mode)
	out, err := cmd.CombinedOutput()
	code := -1
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		code = ee.ExitCode()
	}
	if code != 1 {
		t.Fatalf("%s: exit=%d (%v), want 1; out=%s",
			name, code, err, out)
	}
	wantMsg := "the review pack is missing specs/00-gates.md"
	if !strings.Contains(string(out), wantMsg) {
		t.Fatalf("%s: output %q lacks %q", name, out, wantMsg)
	}
	cacheDir := filepath.Join(dir, ".cache")
	assertNoGlobMatches(t, name+" stage", cacheDir, ".review-pack-*")
	packDir := filepath.Join(cacheDir, "review-pack-"+tree[:8])
	if _, err := os.Stat(packDir); err == nil {
		t.Fatalf("%s: pack %s must not be published", name, packDir)
	}
}
