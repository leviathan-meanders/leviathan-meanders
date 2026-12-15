// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// FullIndex loads every blob in the index for a full-tree check. It
// keeps the staged change list, so rules that judge what changed
// (CheckUntrusted) still see it.
func FullIndex(root string, idx *Index) (*Index, error) {
	entries := make([]Entry, 0, len(idx.Paths))
	for p := range idx.Paths {
		entries = append(entries, Entry{
			Path:    p,
			NewMode: idx.Modes[p], NewSHA: idx.SHAs[p],
		})
	}
	tmp := &Index{Entries: entries}
	if err := loadSizes(root, tmp); err != nil {
		return nil, err
	}
	var total int64
	for i := range tmp.Entries {
		total += loadBytes(&tmp.Entries[i])
		if total > maxFullBytes {
			return nil, fmt.Errorf(
				"the full tree is over the 512 MB memory cap")
		}
	}
	if err := loadContents(root, tmp, true); err != nil {
		return nil, err
	}
	return &Index{
		Entries:  tmp.Entries,
		Paths:    idx.Paths,
		Modes:    idx.Modes,
		SHAs:     idx.SHAs,
		Changed:  idx.Changed,
		oldLinks: idx.oldLinks,
	}, nil
}

// LoadTree reads a commit's tree, not the staged index.
func LoadTree(root, ref string) (*Index, error) {
	out, err := git(root, "ls-tree", "-r", "-z",
		"--full-tree", ref)
	if err != nil {
		return nil, err
	}
	idx := &Index{}
	if err := fillPaths(idx, out, 2, maxTreeEntries); err != nil {
		return nil, err
	}
	return idx, nil
}

// LoadCommit reads a commit's tree and the paths it changed against
// its first parent, or against nothing for a root commit. If the
// change cannot be read, Changed stays nil and every skill must pass.
func LoadCommit(root, ref string) (*Index, error) {
	ref, err := commitID(root, ref)
	if err != nil {
		return nil, err
	}
	idx, err := LoadTree(root, ref)
	if err != nil {
		return nil, err
	}
	if hasGrafts(root) {
		return idx, nil
	}
	out, err := git(root, "rev-list", "--parents", "-n", "1", ref)
	f := strings.Fields(out)
	if err != nil || len(f) == 0 {
		return idx, nil
	}
	args := []string{"diff-tree", "-r", "--no-renames", "--raw",
		"--no-abbrev", "-z", "--no-commit-id", "--ignore-submodules=none"}
	if len(f) == 1 {
		args = append(args, "--root", f[0])
	} else {
		args = append(args, f[1], f[0])
	}
	raw, err := git(root, args...)
	if err != nil {
		return idx, nil
	}
	entries, err := parseRaw(raw)
	if err != nil {
		return idx, nil
	}
	// Keep the raw entries so a caller can read an old mode, which the
	// commit tree alone no longer holds (receipt_legacy.go).
	idx.Entries = entries
	setChanged(idx, entries)
	return idx, nil
}

// hasGrafts reports a local info/grafts or shallow file. Either can
// change or cut a commit's parents without a replace ref, so the
// change is then not known and every skill must pass. If a path
// cannot be read, the answer is yes. One git call asks for both
// paths, in order.
func hasGrafts(root string) bool {
	out, err := git(root, "rev-parse", "--git-path", "info/grafts",
		"--git-path", "shallow")
	paths := strings.Split(strings.TrimSpace(out), "\n")
	if err != nil || len(paths) != 2 {
		return true
	}
	for _, p := range paths {
		p = strings.TrimSpace(p)
		if p == "" {
			return true
		}
		if !filepath.IsAbs(p) {
			p = filepath.Join(root, p)
		}
		if _, err := os.Lstat(p); !errors.Is(err, os.ErrNotExist) {
			return true
		}
	}
	return false
}

// fillPaths parses ls-files -s or ls-tree -r records into the index
// maps. sha is the field that holds the object ID (1 for ls-files, 2
// for ls-tree). A tree with more than limit paths is refused as soon
// as the count passes the limit, before the maps grow further.
func fillPaths(idx *Index, out string, sha, limit int) error {
	idx.Paths = map[string]bool{}
	idx.Modes = map[string]string{}
	idx.SHAs = map[string]string{}
	for _, rec := range strings.Split(out, "\x00") {
		if rec == "" {
			continue
		}
		tab := strings.IndexByte(rec, '\t')
		if tab < 0 {
			return fmt.Errorf("bad tree record")
		}
		meta := strings.Fields(rec[:tab])
		p := rec[tab+1:]
		if len(meta) != 3 || p == "" {
			return fmt.Errorf("bad tree record")
		}
		idx.Paths[p] = true
		idx.Modes[p] = meta[0]
		idx.SHAs[p] = meta[sha]
		if len(idx.Paths) > limit {
			return fmt.Errorf("tree has over %d paths", limit)
		}
	}
	return nil
}

// blobAt reads an index blob by path through the size-capped batch
// reader, so an oversized blob is refused before it is loaded.
func blobAt(root string, idx *Index, p string) ([]byte, error) {
	m, err := readBlobs(root, idx, []string{p})
	if err != nil {
		return nil, err
	}
	return m[p], nil
}

// readBlobs loads several blobs in one git cat-file batch.
func readBlobs(root string, idx *Index,
	paths []string) (map[string][]byte, error) {
	out := map[string][]byte{}
	if len(paths) == 0 {
		return out, nil
	}
	entries := make([]Entry, len(paths))
	pos := make([]int, len(paths))
	shas := make([]string, len(paths))
	for i, p := range paths {
		sha := idx.SHAs[p]
		if sha == "" {
			return nil, fmt.Errorf("%s is not in the index", p)
		}
		entries[i] = Entry{Path: p, NewSHA: sha,
			Binary: IsBinaryPath(p)}
		pos[i] = i
		shas[i] = sha
	}
	tmp := &Index{Entries: entries}
	if err := readBatch(root, shas, pos, 0, tmp); err != nil {
		return nil, err
	}
	for i, p := range paths {
		out[p] = tmp.Entries[i].Content
	}
	return out, nil
}

func safeEnv() []string {
	drop := map[string]bool{
		"GIT_INDEX_FILE": true, "GIT_DIR": true,
		"GIT_WORK_TREE": true, "GIT_COMMON_DIR": true,
		"GIT_REPLACE_REF_BASE":             true,
		"GIT_OBJECT_DIRECTORY":             true,
		"GIT_ALTERNATE_OBJECT_DIRECTORIES": true,
		"GIT_NAMESPACE":                    true, "GIT_SHALLOW_FILE": true,
		"GIT_CONFIG": true, "GIT_EXEC_PATH": true,
		"GIT_ATTR_SOURCE": true, "GIT_TEMPLATE_DIR": true,
		"GIT_EXTERNAL_DIFF": true, "GIT_GRAFT_FILE": true,
		"GODEBUG": true,
	}
	var env []string
	for _, kv := range os.Environ() {
		// Windows reads a variable name in any case, so git_dir is
		// GIT_DIR there. Names are compared in upper case everywhere.
		name, _, _ := strings.Cut(kv, "=")
		key := strings.ToUpper(name)
		if drop[key] || strings.HasPrefix(key, "GIT_CONFIG_") {
			continue
		}
		env = append(env, kv)
	}
	return append(env, "GIT_NO_REPLACE_OBJECTS=1")
}

// commitID resolves ref to one commit ID, once, so every later step
// reads the same commit even if a branch moves meanwhile.
func commitID(root, ref string) (string, error) {
	out, err := git(root, "rev-parse", "--verify", "--end-of-options",
		ref+"^{commit}")
	sha := strings.TrimSpace(out)
	if err != nil || !isObjectID(sha) {
		return "", fmt.Errorf("cannot read commit %q: %v", ref, err)
	}
	return sha, nil
}
