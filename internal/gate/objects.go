// Copyright 2026 The Leviathan Meanders Authors.
// SPDX-License-Identifier: Apache-2.0

package gate

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// objectGitDir, when set, makes every Git call read this bare
// repository (--git-dir) instead of the repository at root (-C). It is
// used only for an untrusted candidate that exists as Git objects and
// is never checked out (spec 00 §3.2, REQ-00-127).
var objectGitDir string

// trustedPushURL is the origin push URL of the trusted checkout, read
// before objectGitDir is set, so the badge-slug check still knows the
// trusted slug while Git reads the scratch repo (spec 00 §3.2.1).
var trustedPushURL string

// SetObjectGitDir points every later Git call at the bare scratch
// repository dir. dir must be an absolute path with no ".." part, and
// must sit inside root/.cache/untrusted once every link is resolved.
// It must be a bare repository with no work tree and no borrowed
// object store. Example: {CACHE_ROOT}/untrusted/pr-12.git is accepted;
// a link from there to a folder elsewhere is refused.
func SetObjectGitDir(root, dir string) error {
	resolved, err := untrustedDirPath(root, dir)
	if err != nil {
		return err
	}
	if err := checkBareLayout(resolved); err != nil {
		return err
	}
	out, err := gitAtDir(resolved, "rev-parse", "--is-bare-repository")
	if err != nil || strings.TrimSpace(out) != "true" {
		return fmt.Errorf("%s is not a bare Git repository; "+
			"create it with git init --bare", dir)
	}
	if url, err := pushURL(root); err == nil {
		trustedPushURL = url
	}
	objectGitDir = resolved
	return nil
}

// untrustedDirPath checks the shape of dir and returns its resolved
// path inside root/.cache/untrusted.
func untrustedDirPath(root, dir string) (string, error) {
	if !filepath.IsAbs(dir) {
		return "", fmt.Errorf("the candidate folder %q must be an "+
			"absolute path", dir)
	}
	for _, part := range strings.FieldsFunc(dir, isPathSep) {
		if part == ".." {
			return "", fmt.Errorf("the candidate folder %q must not "+
				"contain a \"..\" part", dir)
		}
	}
	rootReal, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", fmt.Errorf("cannot resolve the repository root: %v",
			err)
	}
	resolved, err := filepath.EvalSymlinks(filepath.Clean(dir))
	if err != nil {
		return "", fmt.Errorf("cannot resolve the candidate folder "+
			"%q: %v", dir, err)
	}
	base := filepath.Join(rootReal, ".cache", "untrusted")
	rel, err := filepath.Rel(base, resolved)
	if err != nil || rel == "." || !filepath.IsLocal(rel) {
		return "", fmt.Errorf("the candidate folder %q must be "+
			"inside .cache/untrusted under the repository root", dir)
	}
	// A Windows junction is not resolved by EvalSymlinks, so every
	// folder from .cache down to the candidate must be a plain folder.
	walk := []string{".cache", "untrusted"}
	walk = append(walk, strings.FieldsFunc(rel, isPathSep)...)
	cur := rootReal
	for _, part := range walk {
		cur = filepath.Join(cur, part)
		if !isPlainDir(cur) {
			return "", fmt.Errorf("%s must be a plain folder, not a "+
				"link or junction", cur)
		}
	}
	return resolved, nil
}

func isPathSep(r rune) bool { return r == '/' || r == '\\' }

// isPlainDir reports a real folder that is not a link, a junction,
// or any other reparse point.
func isPlainDir(p string) bool {
	fi, err := os.Lstat(p)
	if err != nil {
		return false
	}
	m := fi.Mode()
	return m.IsDir() && m&(fs.ModeSymlink|fs.ModeIrregular) == 0
}

// checkBareLayout refuses a folder that is not laid out like a bare
// repository, or that borrows objects or a common folder from
// elsewhere, which would let Git read objects outside the scratch
// folder.
func checkBareLayout(dir string) error {
	fi, err := os.Lstat(filepath.Join(dir, "HEAD"))
	if err != nil || !fi.Mode().IsRegular() {
		return fmt.Errorf("%s has no HEAD file; it is not a bare "+
			"Git repository", dir)
	}
	if !isPlainDir(filepath.Join(dir, "objects")) {
		return fmt.Errorf("%s has no plain objects folder; it is not "+
			"a bare Git repository", dir)
	}
	for _, name := range []string{".git", "index", "commondir",
		"gitdir", filepath.Join("objects", "info", "alternates"),
		filepath.Join("objects", "info", "http-alternates")} {
		_, err := os.Lstat(filepath.Join(dir, name))
		if !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("%s must not hold %s: a candidate "+
				"repository is bare and keeps its own objects",
				dir, filepath.ToSlash(name))
		}
	}
	return nil
}

// gitAtDir runs one Git plumbing call against the bare folder dir
// before it is trusted as objectGitDir.
func gitAtDir(dir string, args ...string) (string, error) {
	return gitAtDirWithin(dir, gitTimeout, args...)
}

// gitAtDirWithin is gitAtDir with an explicit time limit (E-145).
func gitAtDirWithin(dir string, limit time.Duration,
	args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	full := append(append([]string{}, gitSafe...), "--git-dir="+dir)
	cmd := exec.CommandContext(ctx, "git", append(full, args...)...)
	cmd.WaitDelay = waitDelay
	cmd.Env = safeEnv()
	var out bytes.Buffer
	var errb stderrHead
	cmd.Stdout = &out
	cmd.Stderr = &errb
	if err := cmd.Run(); err != nil {
		if terr := gitTimedOut(ctx, limit, args,
			errb.String()); terr != nil {
			return "", terr
		}
		return "", fmt.Errorf("git %s failed: %v%s",
			strings.Join(args, " "), err, gitErrLine(errb.String()))
	}
	return out.String(), nil
}

// LoadTreePair reads the head commit's whole tree and the paths that
// changed from base to head, straight from Git objects. Every blob in
// the head tree is loaded, not only the changed ones, so the
// whole-tree checks see the candidate exactly. Every read is done
// twice and must match byte for byte (REQ-00-127).
func LoadTreePair(root, base, head string) (*Index, error) {
	baseID, err := commitID(root, base)
	if err != nil {
		return nil, err
	}
	headID, err := commitID(root, head)
	if err != nil {
		return nil, err
	}
	tree, err := gitTwice(root, "ls-tree", "-r", "-z", "--full-tree",
		headID)
	if err != nil {
		return nil, err
	}
	raw, err := gitTwice(root, "diff-tree", "-r", "-z", "--raw",
		"--no-renames", "--no-abbrev", "--no-commit-id",
		"--ignore-submodules=none", baseID, headID)
	if err != nil {
		return nil, err
	}
	idx := &Index{}
	if err := fillPaths(idx, tree, 2, maxTreeEntries); err != nil {
		return nil, err
	}
	changed, err := parseRaw(raw)
	if err != nil {
		return nil, err
	}
	if err := pairAgrees(idx, changed); err != nil {
		return nil, err
	}
	setChanged(idx, changed)
	if err := loadPairBlobs(root, idx); err != nil {
		return nil, err
	}
	return idx, nil
}

// gitTwice runs one Git read twice and requires identical output.
func gitTwice(root string, args ...string) (string, error) {
	first, err := git(root, args...)
	if err != nil {
		return "", err
	}
	again, err := git(root, args...)
	if err != nil {
		return "", err
	}
	if again != first {
		return "", errObjectsMoved
	}
	return first, nil
}

// pairAgrees checks that the diff and the head tree describe the same
// commit: every added or changed path is in the tree with the same
// object and mode, and every deleted path is gone.
func pairAgrees(idx *Index, changed []Entry) error {
	for _, e := range changed {
		if e.Deleted {
			if idx.Paths[e.Path] {
				return errObjectsMoved
			}
			continue
		}
		if idx.SHAs[e.Path] != e.NewSHA ||
			idx.Modes[e.Path] != e.NewMode {
			return errObjectsMoved
		}
	}
	return nil
}

// pairReadCap is the cap for each of the two reads, so both copies
// together stay inside the 512 MB full-tree cap (REQ-00-087).
const pairReadCap = 256000000 // half of maxFullBytes

// loadPairBlobs loads the size and content of every head blob twice
// and keeps the first read only if the second matches it.
func loadPairBlobs(root string, idx *Index) error {
	first, err := headBlobs(root, idx, pairReadCap)
	if err != nil {
		return err
	}
	again, err := headBlobs(root, idx, pairReadCap)
	if err != nil {
		return err
	}
	return keepIfSame(idx, first, again)
}

// keepIfSame keeps the first read in idx only if the second read has
// the same paths, sizes, kinds, and bytes.
func keepIfSame(idx *Index, first, again []Entry) error {
	if len(first) != len(again) {
		return errObjectsMoved
	}
	for i := range first {
		a, b := &first[i], &again[i]
		if a.Path != b.Path || a.Size != b.Size ||
			a.Binary != b.Binary || !bytes.Equal(a.Content, b.Content) {
			return errObjectsMoved
		}
	}
	idx.Entries = first
	return nil
}

// headBlobs builds one entry per head-tree path, sorted by path, and
// loads sizes and contents under limit bytes.
func headBlobs(root string, idx *Index, limit int64) ([]Entry, error) {
	paths := make([]string, 0, len(idx.Paths))
	for p := range idx.Paths {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	entries := make([]Entry, 0, len(paths))
	for _, p := range paths {
		entries = append(entries, Entry{Path: p,
			NewMode: idx.Modes[p], NewSHA: idx.SHAs[p]})
	}
	headIdx := &Index{Entries: entries}
	if err := loadSizes(root, headIdx); err != nil {
		return nil, err
	}
	var total int64
	for i := range headIdx.Entries {
		total += loadBytes(&headIdx.Entries[i])
		if total > limit {
			return nil, fmt.Errorf("the candidate tree is over the "+
				"%d byte read cap (two reads share the 512 MB "+
				"memory cap)", limit)
		}
	}
	if err := loadContents(root, headIdx, true); err != nil {
		return nil, err
	}
	return headIdx.Entries, nil
}

var errObjectsMoved = errors.New(
	"the candidate objects changed while the gate read them; retry")
