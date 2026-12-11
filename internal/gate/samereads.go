// SPDX-License-Identifier: Apache-2.0
package gate

import "errors"

// sameIndex confirms that the two index reads (diff --cached and
// ls-files) saw the same tree. A `git add` between them would let the
// checks read old blobs while the receipt binds new ones.
func sameIndex(idx *Index) error {
	for _, e := range idx.Entries {
		if e.Deleted {
			if idx.Paths[e.Path] {
				return errIndexMoved
			}
			continue
		}
		if idx.SHAs[e.Path] != e.NewSHA ||
			idx.Modes[e.Path] != e.NewMode {
			return errIndexMoved
		}
	}
	return nil
}

// sameReads repeats both index reads and requires each to match its
// first read byte for byte: the staged diff (a path staged or
// unstaged in between changes it) and ls-files (a path staged and
// restored in between changes it).
func sameReads(root, diff, files string) error {
	if err := sameDiff(root, diff); err != nil {
		return err
	}
	again, err := git(root, "ls-files", "-s", "-z")
	if err != nil {
		return err
	}
	if again != files {
		return errIndexMoved
	}
	return nil
}

// sameDiff reads the staged diff again after ls-files and requires it
// to be identical to the first read. A path staged or unstaged in
// between changes the diff, so the whole tree is covered, not only the
// paths of the first read.
func sameDiff(root, first string) error {
	again, err := git(root, "diff", "--cached", "--raw", "-z",
		"--no-renames", "--no-abbrev", "--ignore-submodules=none")
	if err != nil {
		return err
	}
	if again != first {
		return errIndexMoved
	}
	return nil
}

var errIndexMoved = errors.New(
	"the index changed while the gate read it; retry")
