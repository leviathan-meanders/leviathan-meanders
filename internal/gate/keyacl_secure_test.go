// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os/exec"
	"os/user"
	"runtime"
	"testing"
)

// secureKey strips inherited Windows ACEs so test keys are owner-only.
func secureKey(t *testing.T, p string) {
	t.Helper()
	if runtime.GOOS != "windows" {
		return
	}
	u, err := user.Current()
	if err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("icacls", p, "/inheritance:r",
		"/grant:r", u.Username+":(R)").CombinedOutput()
	if err != nil {
		t.Fatalf("icacls: %v: %s", err, out)
	}
}
