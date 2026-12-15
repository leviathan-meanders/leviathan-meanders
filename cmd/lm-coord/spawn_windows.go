// SPDX-License-Identifier: Apache-2.0
//go:build windows

package main

import "syscall"

// detachedProcess is DETACHED_PROCESS: the child gets no console.
const detachedProcess = 0x00000008

// detachAttr makes the child a detached process in its own group,
// with no window, so it outlives the agent that started it.
func detachAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{
		CreationFlags: detachedProcess |
			syscall.CREATE_NEW_PROCESS_GROUP,
		HideWindow: true,
	}
}
