// Copyright 2026 The Leviathan Meanders Authors.
// SPDX-License-Identifier: Apache-2.0
package gate

// The no-compile check reads an untrusted candidate as Git objects
// only (spec 00 §3.2.1, REQ-00-126, REQ-00-127). It never reads the
// working tree, never builds, and never prunes or creates the cache.
// Example: a parcel is X-rayed in a locked box; nobody opens it yet.

// noCompileSkipNote is the note printed after every skipped check.
const noCompileSkipNote = "runs after adopt in the normal check"

// noCompileSkips are the checks that read the trusted checkout, so
// they add nothing for a candidate that exists only as objects.
var noCompileSkips = []string{
	"CheckGateFiles reads the trusted checkout",
	"CheckLefthookDisk reads the trusted checkout",
	"checkStrayWorktreeOutputs reads the trusted checkout",
	"CheckCache never prunes or creates the cache in this mode",
	"the receipt check needs the signed 52-skill receipt",
	"the freeze check already ran before the fetch (S0)",
	cat("CheckDocsStyle runs the rumdl and Vale binaries on the ",
		"candidate's own configs"),
}

// noCompileDeferred names the checks that need a build tool. They are
// never claimed as passed.
var noCompileDeferred = cat("DEFERRED: Rust fmt/clippy/deny/audit, ",
	"MISRA clang-tidy, lake build run after adopt (Tier 1/CI)")

// CheckNoCompile runs the no-compile checks over a full-tree index.
func CheckNoCompile(root string, idx *Index, r *Report) {
	Check(root, idx, r, Options{NoCompile: true})
}

// checkNoCompile runs every check that reads only the index, the vault
// pins, and Git objects. m is the private deny-list matcher.
func checkNoCompile(root string, idx *Index, r *Report,
	m *denyMatcher, o Options) {
	if o.CI {
		r.Fail("internal/gate", 0,
			"--ci cannot be used with --no-compile",
			"run one mode at a time")
		return
	}
	if idx == nil {
		r.Fail("internal/gate", 0, "the tree index is missing",
			"fix the Git tree and retry")
		return
	}
	for _, s := range noCompileSkips {
		r.Warn("-", 0, "SKIPPED (no-compile): "+s, noCompileSkipNote)
	}
	r.Warn("-", 0, noCompileDeferred, "never claimed as passed")
	CheckRequired(idx, r)
	CheckCopies(root, idx, r)
	CheckHooks(root, idx, r)
	CheckGatePins(root, idx, r)
	CheckAgentPaths(root, idx, r)
	CheckPluginPins(root, idx, r)
	CheckWorkflows(root, idx, r)
	CheckModes(idx, r)
	if objectFilePresent(idx, "LICENSE", r) {
		CheckLicenseFile(idx, root, r)
	}
	if objectFilePresent(idx, ".gitattributes", r) {
		CheckAttributes(root, idx, r)
	}
	CheckCaseDuplicates(idx, r)
	checkTrackedCacheOutputs(idx, r)
	CheckUntrusted(idx, r)
	for _, e := range idx.Entries {
		checkEntry(e, m, r)
	}
	CheckEmptyTracked(idx, r)
	CheckSpecs(idx, r)
	CheckCodeMap(idx, r)
	CheckMarkdownDuplicates(idx, r)
	CheckDocsSuppressions(idx, r)
	CheckBuildTools(idx, r)
	CheckBadgeSlug(root, idx, r)
}

// objectFilePresent fails when a required file is not in the index,
// so the license and attribute checks never fall back to the working
// tree (TC-208). It returns true when the file is present.
func objectFilePresent(idx *Index, p string, r *Report) bool {
	if idx.SHAs[p] != "" {
		return true
	}
	r.Fail(p, 0, "the file is missing from the candidate tree",
		"restore "+p+" in the candidate")
	return false
}
