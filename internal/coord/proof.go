// Copyright 2026 The Leviathan Meanders Authors
// SPDX-License-Identifier: Apache-2.0

package coord

import (
	"errors"
	"strings"
)

// errNoProof is the plain-English refusal for a done with no proof.
var errNoProof = errors.New(strings.Join([]string{
	"a task is done only after a full test run passes: run ",
	"scripts/tier2.sh on the staged tree, then give its tree hash ",
	"(git write-tree) (REQ-00-169)"}, ""))

// SetTestProof sets the check that a full test run passed for a
// tree. The server sets it to the signed Tier 2 stamp check. With
// none set, every done is refused: the board fails closed
// (REQ-00-169). Example: a cook calls a dish done only after the
// taster signs the ticket for that exact plate.
func (b *Board) SetTestProof(proof func(tree string) error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.proof = proof
}

// checkProof refuses a done whose tree is missing, malformed, or has
// no passing full test run.
func (b *Board) checkProof(tree string) error {
	if !isHex64(tree) || b.proof == nil {
		return errNoProof
	}
	if err := b.proof(tree); err != nil {
		return errors.New(errNoProof.Error() + "; the check said: " +
			err.Error())
	}
	return nil
}
