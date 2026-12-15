// SPDX-License-Identifier: Apache-2.0
package main

import (
	"fmt"
	"os"

	"leviathan-meanders/internal/gate"
)

// tier2Stamp runs "tier2-stamp write TREE COV CTX" or
// "tier2-stamp check TREE CTX" (spec 00 §3.1.1, REQ-00-132). check
// prints the stamped coverage and exits 0 only for a valid stamp;
// every other state exits 1, so Tier 2 runs in full.
// Example: the gate stamps your ticket; a forged stamp is a no-entry.
func tier2Stamp(root string, args []string) int {
	switch {
	case len(args) == 4 && args[0] == "write":
		if err := gate.WriteTier2Stamp(root, args[1], args[2],
			args[3]); err != nil {
			return fail(err)
		}
		return 0
	case len(args) == 3 && args[0] == "check":
		cov, err := gate.CheckTier2Stamp(root, args[1], args[2])
		if err != nil {
			fmt.Fprintf(os.Stderr, "Tier 2 runs in full: %v.\n", err)
			return 1
		}
		fmt.Println(cov)
		return 0
	}
	fmt.Fprintln(os.Stderr, "usage: lm-gate tier2-stamp "+
		"write TREE COV CTX | check TREE CTX")
	return 64
}
