// Copyright 2026 The Leviathan Meanders Authors.
// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"crypto/hmac"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// A Tier 2 stamp records that Tier 2 passed for one exact tree, so the
// pre-push hook does not run the same test suite again for a tree it
// already passed (spec 00 §3.1.1, REQ-00-132). The stamp is signed with
// the vault key and names the tree, the coverage, and a context: GOOS,
// GOARCH, the Go version, and the git and Bash versions. The tree hash
// covers tier2.sh, go-shards.sh, and go.mod, so any edit misses the
// stamp for that tree and runs the suite again unless tier2.sh takes
// the REQ-00-132 parent-stamped docs-only fast path. A coverage below
// the 95.0% floor is never written or accepted.
// Example: a receipt for this exact basket; change one item and you
// pay at the till again.

const tier2StampVersion = "tier2-stamp-v1"

// tier2MinCoverage is the statement coverage floor (spec 00 §3.1.1,
// REQ-00-132, E-136; rulebook §11.3 "Coverage at least 95%").
const tier2MinCoverage = 95.0

var errTier2LowCoverage = errors.New("the coverage is below 95.0%")

// stampCovOK reports whether a well-formed coverage meets the floor.
func stampCovOK(cov string) bool {
	v, err := strconv.ParseFloat(cov, 64)
	return err == nil && v >= tier2MinCoverage
}

var (
	stampCovRE = regexp.MustCompile(`^[0-9]{1,3}\.[0-9]$`)
	stampCtxRE = regexp.MustCompile(`^[0-9A-Za-z._+-]{1,200}$`)
)

func tier2StampPath(root, tree string) string {
	return filepath.Join(root, ".cache", "tier2", tree+".stamp")
}

func tier2StampMsg(tree, cov, ctx string) string {
	return strings.Join([]string{tier2StampVersion, tree, cov, ctx}, "|")
}

func checkStampArgs(tree, cov, ctx string) error {
	if !isHex64(tree) {
		return errors.New("the tree must be 64 lower-case hex digits")
	}
	if cov != "" && !stampCovRE.MatchString(cov) {
		return errors.New("the coverage must look like 96.4")
	}
	if cov != "" && !stampCovOK(cov) {
		return errTier2LowCoverage
	}
	if !stampCtxRE.MatchString(ctx) {
		return errors.New("the context holds a character it may not")
	}
	return nil
}

// WriteTier2StampVault signs and stores a pass for tree with coverage
// cov, reading the signing key from an explicit vault directory.
// Example: an agent clone signs its stamp using the main vault key.
func WriteTier2StampVault(
	root, vault, tree, cov, ctx string,
) error {
	if cov == "" {
		return errors.New("the coverage is missing")
	}
	if err := checkStampArgs(tree, cov, ctx); err != nil {
		return err
	}
	key, err := readKeyVault(vault)
	if err != nil {
		return err
	}
	p := tier2StampPath(root, tree)
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return fmt.Errorf("cannot create the stamp folder: %w", err)
	}
	msg := tier2StampMsg(tree, cov, ctx)
	return writeAtomic(p, []byte(msg+"|"+macHex(key, msg)+"\n"))
}

// WriteTier2Stamp signs and stores a pass for tree with coverage cov.
func WriteTier2Stamp(root, tree, cov, ctx string) error {
	return WriteTier2StampVault(root, vaultPath(root), tree, cov, ctx)
}

func checkTier2StampVault(
	root, vault, tree, ctx string,
) (string, error) {
	if err := checkStampArgs(tree, "", ctx); err != nil {
		return "", err
	}
	key, err := readKeyVault(vault)
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(tier2StampPath(root, tree))
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return "", errors.New("no Tier 2 stamp for this tree")
		}
		return "", fmt.Errorf("the Tier 2 stamp cannot be read: %w", err)
	}
	parts := strings.Split(strings.TrimSpace(string(data)), "|")
	if len(parts) != 5 || parts[0] != tier2StampVersion ||
		parts[1] != tree || parts[3] != ctx ||
		!stampCovRE.MatchString(parts[2]) {
		return "", errors.New("the Tier 2 stamp does not match")
	}
	want := macHex(key, tier2StampMsg(tree, parts[2], ctx))
	if !hmac.Equal([]byte(want), []byte(parts[4])) {
		return "", errors.New("the Tier 2 stamp signature is wrong")
	}
	if !stampCovOK(parts[2]) {
		return "", errTier2LowCoverage
	}
	return parts[2], nil
}

// CheckTier2Stamp returns the stamped coverage when a valid stamp for
// tree and ctx exists. Any other state is an error, and Tier 2 runs.
func CheckTier2Stamp(root, tree, ctx string) (string, error) {
	return checkTier2StampVault(root, vaultPath(root), tree, ctx)
}

// VerifyTier2TreeVault checks the signed stamp for tree under root,
// reading the signing key from an explicit vault directory, whatever
// machine context wrote it.
// Example: an agent clone verifies a stamp using the main vault key.
func VerifyTier2TreeVault(root, vault, tree string) (string, error) {
	if !isHex64(tree) {
		return "", errors.New("the tree must be 64 lower-case hex digits")
	}
	data, err := os.ReadFile(tier2StampPath(root, tree))
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return "", errors.New("no Tier 2 stamp for this tree")
		}
		return "", fmt.Errorf("the Tier 2 stamp cannot be read: %w", err)
	}
	parts := strings.Split(strings.TrimSpace(string(data)), "|")
	if len(parts) != 5 {
		return "", errors.New("the Tier 2 stamp does not match")
	}
	return checkTier2StampVault(root, vault, tree, parts[3])
}

// VerifyTier2Tree checks the signed stamp for tree under root
// whatever machine context wrote it: the context is read from the
// stamp and is covered by its signature. The lm-coord board uses it
// so a task is marked done only after a full passing Tier 2 run on
// that exact tree (REQ-00-169, TC-276).
func VerifyTier2Tree(root, tree string) (string, error) {
	return VerifyTier2TreeVault(root, vaultPath(root), tree)
}
