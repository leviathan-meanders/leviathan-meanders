// Copyright 2026 The Leviathan Meanders Authors.
// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"bytes"
	"sort"
	"strings"
)

const (
	// maxUntrustedBlob is the largest single file a candidate may hold.
	maxUntrustedBlob int64 = 50_000_000
	// maxUntrustedTree is the largest total size of a candidate tree.
	maxUntrustedTree int64 = 2_000_000_000
)

// CheckUntrusted refuses the parts of an untrusted candidate that the
// gate cannot review safely (spec 00 §3.2). It reads only idx: the
// changed paths, every path and mode in the head tree, and the blob
// contents. It runs nothing from the candidate.
// Example: a fork that edits lefthook.yml is refused by name, and an
// agent re-writes the idea under the normal gate.
func CheckUntrusted(idx *Index, r *Report) {
	if idx == nil {
		r.Fail("-", 0, "the candidate tree could not be read",
			"load the candidate again with lm-gate check --no-compile")
		return
	}
	checkUntrustedChanged(idx, r)
	modes := untrustedModes(idx)
	for _, p := range untrustedPaths(idx) {
		checkUntrustedPath(p, modes[p], r)
	}
	checkUntrustedBlobs(idx, r)
}

// untrustedPaths returns every head-tree path once, sorted, from
// Paths, Modes, SHAs, and Entries together, so no source is missed.
func untrustedPaths(idx *Index) []string {
	seen := map[string]bool{}
	for p := range idx.Paths {
		seen[p] = true
	}
	for p := range idx.Modes {
		seen[p] = true
	}
	for p := range idx.SHAs {
		seen[p] = true
	}
	for _, e := range idx.Entries {
		if !e.Deleted {
			seen[e.Path] = true
		}
	}
	out := make([]string, 0, len(seen))
	for p := range seen {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}

// untrustedModes merges Modes with the entry modes, so a link that
// only one source lists is still seen.
func untrustedModes(idx *Index) map[string]string {
	out := make(map[string]string, len(idx.Modes))
	for p, m := range idx.Modes {
		out[p] = m
	}
	for _, e := range idx.Entries {
		if e.NewMode == "120000" || e.NewMode == "160000" ||
			out[e.Path] == "" {
			out[e.Path] = e.NewMode
		}
	}
	return out
}

// checkUntrustedChanged applies the rules that cover changed paths
// only: gate files, agent configs, and UI lockfiles.
func checkUntrustedChanged(idx *Index, r *Report) {
	if idx.Changed == nil {
		r.Fail("-", 0, "the list of changed paths is unknown",
			"stage the candidate, or give --git-dir with --base "+
				"and --head, so the gate can compare them")
		return
	}
	for _, p := range idx.Changed {
		switch {
		case isGatePinned(p):
			r.Fail(p, 0, "a fork may never change gate files",
				"an agent re-writes the idea under the normal gate")
		case isUntrustedConfig(p):
			r.Fail(p, 0,
				"a fork may not change an agent or tool config",
				"drop the change; an agent re-writes it under "+
					"the normal gate")
		case isUILockfile(p):
			r.Fail(p, 0,
				"a UI lockfile change cannot be reviewed yet "+
					"(pnpm is not pinned)",
				"drop the lockfile change; the owner adds the "+
					"library by hand")
		}
	}
}

// checkUntrustedPath applies the whole-tree rules to one path.
func checkUntrustedPath(p, mode string, r *Report) {
	if why := badUntrustedName(p); why != "" {
		r.Fail(p, 0, why, "rename the path to plain, safe parts")
	}
	if mode == "120000" || mode == "160000" {
		r.Fail(p, 0, "symlinks and submodules are banned",
			"replace it with a regular file")
	}
	if isGitmodules(p) {
		r.Fail(p, 0, "a .gitmodules file is banned",
			"remove it; submodules are not allowed")
	}
	if isOutputPath(p) {
		r.Fail(p, 0, "build or cache output must not be tracked",
			"remove the file from the candidate")
	}
}

// checkUntrustedBlobs applies the size, attribute, and hook-token
// rules to the loaded blobs.
func checkUntrustedBlobs(idx *Index, r *Report) {
	changed := map[string]bool{}
	for _, p := range idx.Changed {
		changed[p] = true
	}
	var total int64
	for _, e := range idx.Entries {
		if e.Deleted {
			continue
		}
		size := e.Size
		if n := int64(len(e.Content)); n > size {
			size = n
		}
		total += size
		if size > maxUntrustedBlob {
			r.Fail(e.Path, 0, "the file is over 50 MB",
				"remove it or keep it outside Git")
		}
		if isAttributesFile(e.Path) {
			checkUntrustedAttrs(e, r)
		}
		if changed[e.Path] && isHookFile(e.Path) &&
			bytes.Contains(e.Content, []byte("--no-compile")) {
			r.Fail(e.Path, 0,
				"a hook may not name --no-compile",
				"remove the token; hooks run the normal check")
		}
	}
	if total > maxUntrustedTree {
		r.Fail("-", 0, "the candidate tree is over 2 GB",
			"split the change or remove large files")
	}
}

// checkUntrustedAttrs refuses .gitattributes lines that set drivers,
// encodings, or export rules.
func checkUntrustedAttrs(e Entry, r *Report) {
	for i, line := range strings.Split(string(e.Content), "\n") {
		if name := riskyAttribute(line); name != "" {
			r.Fail(e.Path, i+1,
				"the attribute "+name+" is banned in a candidate",
				"remove the "+name+" attribute")
		}
	}
}
