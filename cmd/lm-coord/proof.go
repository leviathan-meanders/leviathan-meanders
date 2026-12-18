// Copyright 2026 The Leviathan Meanders Authors
// SPDX-License-Identifier: Apache-2.0

package main

import "leviathan-meanders/internal/gate"

// stampProof is the board's done check: a signed Tier 2 stamp for the
// tree under the main checkout's .cache, checked against
// policy/gate.key under vault (REQ-00-169). Example: a done for a tree
// no full run passed is refused.
func stampProof(root, vault string) func(tree string) error {
	return func(tree string) error {
		_, err := gate.VerifyTier2TreeVault(root, vault, tree)
		return err
	}
}
