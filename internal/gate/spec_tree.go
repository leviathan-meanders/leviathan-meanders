// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"sort"
	"strings"
)

// specCandidate reports a path under specs/ ending in .md, in any
// letter case. Example: "specs/00-gates.md" and "specs/99-EVIL.MD"
// are candidates; a file outside specs/ is not.
func specCandidate(p string) bool {
	low := strings.ToLower(p)
	return strings.HasPrefix(low, "specs/") &&
		strings.HasSuffix(low, ".md")
}

// specFileMode reports whether an index mode is a regular file. A
// symlink (120000), gitlink (160000), or deleted path (000000) is not.
func specFileMode(mode string) bool {
	return mode == "" || strings.HasPrefix(mode, "100")
}

// LoadSpecs builds the index CheckSpecs checks: every tracked spec
// candidate plus every staged spec entry, with its flags intact,
// sorted by path (REQ-00-164, TC-265). Unchanged tracked specs come
// from the index maps, and their blobs are read in one batch.
func LoadSpecs(root string, idx *Index) (*Index, error) {
	out := &Index{
		Paths: idx.Paths, Modes: idx.Modes, SHAs: idx.SHAs,
		Changed: idx.Changed,
	}
	seen := map[string]bool{}
	for _, e := range idx.Entries {
		if !specCandidate(e.Path) {
			continue
		}
		seen[e.Path] = true
		if e.Deleted {
			out.Entries = append(out.Entries, e)
			continue
		}
		if !specFileMode(e.NewMode) {
			continue
		}
		out.Entries = append(out.Entries, e)
	}
	for p := range idx.Paths {
		if seen[p] || !specCandidate(p) || !specFileMode(idx.Modes[p]) {
			continue
		}
		out.Entries = append(out.Entries, Entry{
			Path: p, NewMode: idx.Modes[p], NewSHA: idx.SHAs[p],
			Binary: IsBinaryPath(p),
		})
	}
	sort.SliceStable(out.Entries, func(i, j int) bool {
		return out.Entries[i].Path < out.Entries[j].Path
	})
	if err := fillSpecContents(root, idx, out); err != nil {
		return nil, err
	}
	return out, nil
}

// fillSpecContents reads the content of every included spec that has
// none yet, in one cat-file batch. A deleted, type-changed, or binary
// entry is skipped because CheckSpecs skips it.
func fillSpecContents(root string, idx, out *Index) error {
	var missing []string
	read := &Index{SHAs: map[string]string{}}
	for p, sha := range idx.SHAs {
		read.SHAs[p] = sha
	}
	for i := range out.Entries {
		e := &out.Entries[i]
		if e.NewSHA != "" {
			read.SHAs[e.Path] = e.NewSHA
		}
		if e.Deleted || e.TypeChanged || e.Binary || e.Content != nil {
			continue
		}
		missing = append(missing, e.Path)
	}
	if len(missing) == 0 {
		return nil
	}
	got, err := readBlobs(root, read, missing)
	if err != nil {
		return err
	}
	for i := range out.Entries {
		e := &out.Entries[i]
		if e.Content != nil {
			continue
		}
		if data, ok := got[e.Path]; ok {
			e.Content = data
		}
	}
	return nil
}

// CheckTrackedSpecs validates every tracked spec, changed or not, so
// a thin committed spec blocks every commit (REQ-00-164, TC-265).
func CheckTrackedSpecs(root string, idx *Index, r *Report) {
	specs, err := LoadSpecs(root, idx)
	if err != nil {
		r.Fail("specs/", 0,
			"cannot read every tracked spec: "+err.Error(),
			"fix the Git objects and retry")
		return
	}
	CheckSpecs(specs, r)
	CheckCodeMap(specs, r)
}
