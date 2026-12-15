// SPDX-License-Identifier: Apache-2.0
//go:build !windows

package main

import "syscall"

// detachAttr puts the child in its own session, so it outlives the
// agent that started it.
func detachAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{Setsid: true}
}
