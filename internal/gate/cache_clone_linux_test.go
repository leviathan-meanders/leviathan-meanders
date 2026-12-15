// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"testing"
)

// makeCloneLink links link to the folder target with a symlink.
func makeCloneLink(t *testing.T, link, target string) {
	t.Helper()
	if err := os.Symlink(target, link); err != nil {
		t.Fatalf("symlink: %v", err)
	}
}
