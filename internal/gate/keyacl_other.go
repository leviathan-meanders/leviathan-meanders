//go:build !windows

// SPDX-License-Identifier: Apache-2.0
package gate

// keyACL is handled by the POSIX mode check on other systems.
func keyACL(path string) error {
	return nil
}
