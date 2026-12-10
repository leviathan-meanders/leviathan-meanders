// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"os/exec"
	"os/user"
	"runtime"
	"testing"
)

// secureKey makes a test key owner-only: mode 0600 on Linux, and no
// inherited ACEs on Windows.
func secureKey(t *testing.T, p string) {
	t.Helper()
	if runtime.GOOS != "windows" {
		if err := os.Chmod(p, 0o600); err != nil {
			t.Fatal(err)
		}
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
