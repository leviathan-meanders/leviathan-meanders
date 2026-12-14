// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"path/filepath"
	"testing"
)

// TC-134: heavy-mutate.sh is a heavy script, so it refuses to start on
// a developer PC outside GitHub Actions before it runs go or the tool.
func TestHeavyMutateRefusesDeveloperPC(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	called := filepath.Join(dir, "called")
	stub := "#!/usr/bin/env bash\n: > \"" + filepath.ToSlash(called) +
		"\"\n"
	for _, n := range []string{"go", "gremlins"} {
		writeLines(t, filepath.Join(bin, n), 0)
		if err := os.WriteFile(filepath.Join(bin, n), []byte(stub),
			0o700); err != nil {
			t.Fatal(err)
		}
	}
	script := repoScript(t, "heavy-mutate.sh")
	path := "PATH=" + filepath.ToSlash(bin) + string(os.PathListSeparator) +
		os.Getenv("PATH")
	for _, ga := range []string{"GITHUB_ACTIONS=", "GITHUB_ACTIONS=false",
		"GITHUB_ACTIONS=TRUE"} {
		env := []string{ga, path, "MUT=./internal/gate",
			"RUNNER_TEMP=" + filepath.ToSlash(dir)}
		out, code := runShardScript(t, dir, script, env, "1", "1")
		if code != 2 || out != "" {
			t.Errorf("%s: got %q exit %d, want refusal exit 2",
				ga, out, code)
		}
	}
	if _, err := os.Stat(called); err == nil {
		t.Error("heavy-mutate.sh ran go or the tool on a developer PC")
	}
}
