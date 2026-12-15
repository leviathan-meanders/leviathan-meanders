// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os/exec"
	"testing"
)

// makeCloneLink links link to the folder target with a directory
// junction, which needs no special Windows privilege.
func makeCloneLink(t *testing.T, link, target string) {
	t.Helper()
	out, err := exec.Command("cmd", "/c", "mklink", "/J", link,
		target).CombinedOutput()
	if err != nil {
		t.Fatalf("mklink: %v: %s", err, out)
	}
}
