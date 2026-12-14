// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// gitTimeout is 30 seconds.
const gitTimeout time.Duration = 30_000_000_000

// maxBatchWait caps a cat-file batch read at 90 seconds.
const maxBatchWait time.Duration = 90_000_000_000

// Entry is one staged path.
type Entry struct {
	Path        string
	Status      string
	OldMode     string
	NewMode     string
	OldSHA      string
	NewSHA      string
	Size        int64
	Content     []byte
	Deleted     bool
	TypeChanged bool
	Binary      bool
}

// Index is the staged tree.
type Index struct {
	Entries []Entry
	Paths   map[string]bool
	Modes   map[string]string
	SHAs    map[string]string
	// Changed holds every path the change touches. Nil means the
	// change is not known, and then every skill must pass.
	Changed []string
	// oldPins holds the retired skill pins that still count for this
	// commit, set only by VerifyRef (skill_history.go).
	oldPins map[string]map[string]bool
	// oldLinks holds changed paths that were links or submodules
	// before the change, so one turned into a file still counts.
	oldLinks map[string]bool
}

// setChanged fills Changed and oldLinks from the raw diff entries.
func setChanged(idx *Index, entries []Entry) {
	idx.Changed = make([]string, 0, len(entries))
	idx.oldLinks = map[string]bool{}
	for _, e := range entries {
		idx.Changed = append(idx.Changed, e.Path)
		if e.OldMode == "120000" || e.OldMode == "160000" {
			idx.oldLinks[e.Path] = true
		}
	}
}

// LoadIndex reads the raw staged tree, not the working tree.
func LoadIndex(root string) (*Index, error) {
	raw, err := git(root, "diff", "--cached", "--raw", "-z",
		"--no-renames", "--no-abbrev", "--ignore-submodules=none")
	if err != nil {
		return nil, err
	}
	entries, err := parseRaw(raw)
	if err != nil {
		return nil, err
	}
	if len(entries) > maxIndexEntries {
		return nil, fmt.Errorf("staged paths: %d; limit is %d",
			len(entries), maxIndexEntries)
	}
	files, err := git(root, "ls-files", "-s", "-z")
	if err != nil {
		return nil, err
	}
	idx := &Index{Entries: entries}
	setChanged(idx, entries)
	if err := fillPaths(idx, files, 1, maxTreeEntries); err != nil {
		return nil, err
	}
	if err := sameIndex(idx); err != nil {
		return nil, err
	}
	if err := sameReads(root, raw, files); err != nil {
		return nil, err
	}
	if err := loadSizes(root, idx); err != nil {
		return nil, err
	}
	if err := loadContents(root, idx, false); err != nil {
		return nil, err
	}
	return idx, nil
}

func parseRaw(raw string) ([]Entry, error) {
	parts := strings.Split(raw, "\x00")
	var entries []Entry
	for i := 0; i+1 < len(parts); i += 2 {
		head := strings.TrimPrefix(parts[i], ":")
		path := parts[i+1]
		fields := strings.Fields(head)
		if len(fields) != 5 || path == "" {
			return nil, fmt.Errorf("cannot parse raw diff at %q",
				parts[i])
		}
		e := Entry{
			Path:    path,
			OldMode: fields[0],
			NewMode: fields[1],
			OldSHA:  fields[2],
			NewSHA:  fields[3],
			Status:  fields[4],
		}
		switch e.Status {
		case "A", "M":
		case "D":
			e.Deleted = true
		case "T":
			e.TypeChanged = true
		case "U":
			return nil, fmt.Errorf(
				"an unmerged path must be resolved first")
		default:
			return nil, fmt.Errorf(
				"an unknown staged status %q must be fixed",
				e.Status)
		}
		if e.NewMode == "160000" {
			e.Binary = true
		}
		entries = append(entries, e)
	}
	return entries, nil
}

func loadSizes(root string, idx *Index) error {
	shas := make([]string, 0, len(idx.Entries))
	pos := make([]int, 0, len(idx.Entries))
	for i := range idx.Entries {
		e := &idx.Entries[i]
		if e.Deleted || e.NewSHA == "" || e.NewMode == "160000" {
			continue
		}
		shas = append(shas, e.NewSHA)
		pos = append(pos, i)
	}
	if len(shas) == 0 {
		return nil
	}
	out, err := gitInput(root, strings.Join(shas, "\n")+"\n",
		"cat-file", "--batch-check")
	if err != nil {
		return err
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != len(shas) {
		return fmt.Errorf("cat-file size output mismatch")
	}
	for n, line := range lines {
		f := strings.Fields(line)
		if len(f) != 3 || f[1] != "blob" {
			return fmt.Errorf("cannot read blob size: %s", line)
		}
		size, err := strconv.ParseInt(f[2], 10, 64)
		if err != nil {
			return fmt.Errorf("bad blob size: %s", line)
		}
		idx.Entries[pos[n]].Size = size
	}
	return nil
}

func loadContents(root string, idx *Index, full bool) error {
	chunks, err := contentBatch(idx, full)
	if err != nil {
		return err
	}
	for _, c := range chunks {
		if err := readBatch(root, c.shas, c.pos, c.total, idx); err != nil {
			return err
		}
	}
	return nil
}

type contentChunk struct {
	shas  []string
	pos   []int
	total int64
}

func contentBatch(idx *Index, full bool) ([]contentChunk, error) {
	var chunks []contentChunk
	cur := contentChunk{}
	for i := range idx.Entries {
		e := &idx.Entries[i]
		if e.Deleted || e.NewMode == "160000" {
			continue
		}
		e.Binary = IsBinaryPath(e.Path)
		if e.Size <= 0 || e.Size > sizeLimit(e.Path) {
			continue
		}
		load := loadBytes(e)
		if cur.total+load > maxLoadBytes {
			if !full {
				return nil, fmt.Errorf(
					"staged content is %d bytes; limit is %d; "+
						"commit in smaller batches",
					cur.total+load, int64(maxLoadBytes))
			}
			chunks = append(chunks, cur)
			cur = contentChunk{}
		}
		cur.shas = append(cur.shas, e.NewSHA)
		cur.pos = append(cur.pos, i)
		cur.total += load
	}
	if len(cur.shas) > 0 {
		chunks = append(chunks, cur)
	}
	return chunks, nil
}

func loadBytes(e *Entry) int64 {
	if e.Binary && e.Size > maxCodeBytes {
		return maxCodeBytes
	}
	return e.Size
}

func readBatch(root string, shas []string, pos []int,
	total int64, idx *Index) error {
	wait := gitTimeout
	if extra := time.Duration(total/(2<<20)) * time.Second; extra > 0 {
		wait += extra
	}
	wait = min(wait, maxBatchWait)
	ctx, cancel := context.WithTimeout(context.Background(), wait)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git",
		gitArgs(root, []string{"cat-file", "--batch"})...)
	cmd.WaitDelay = waitDelay
	cmd.Env = safeEnv()
	cmd.Stdin = strings.NewReader(strings.Join(shas, "\n") + "\n")
	var errb bytes.Buffer
	cmd.Stderr = &errb
	out, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("cat-file pipe: %v", err)
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("cat-file start: %v", err)
	}
	r := bufio.NewReader(out)
	if err := readBatchBodies(r, shas, pos, idx); err != nil {
		// Stop git first: it may be blocked writing to the pipe.
		cancel()
		_ = cmd.Wait()
		return err
	}
	if err := cmd.Wait(); err != nil {
		return fmt.Errorf("cat-file: %v: %s", err, errb.String())
	}
	return nil
}

func readBatchBodies(r *bufio.Reader, shas []string, pos []int,
	idx *Index) error {
	var total int64
	for n := range shas {
		hex, size, err := readBatchHeader(r)
		if err != nil {
			return fmt.Errorf("cat-file: %v", err)
		}
		if hex != shas[n] {
			return fmt.Errorf("cat-file order mismatch")
		}
		e := &idx.Entries[pos[n]]
		if size < 0 || size > sizeLimit(e.Path) {
			return fmt.Errorf("cat-file reported a bad blob size")
		}
		keep := size
		if e.Binary && keep > maxCodeBytes {
			keep = maxCodeBytes
		}
		if total+keep > maxLoadBytes {
			return fmt.Errorf("blob batch is over the memory cap")
		}
		total += keep
		body := make([]byte, keep)
		if _, err := io.ReadFull(r, body); err != nil {
			return fmt.Errorf("cat-file body: %v", err)
		}
		// Skip the part of a large binary blob that is not kept;
		// for every other blob this copies zero bytes.
		if _, err := io.CopyN(io.Discard, r, size-keep); err != nil {
			return fmt.Errorf("cat-file skip: %v", err)
		}
		if _, err := r.ReadByte(); err != nil {
			return fmt.Errorf("cat-file trailer: %v", err)
		}
		e.Content = body
	}
	return nil
}

func readBatchHeader(r *bufio.Reader) (string, int64, error) {
	line, err := r.ReadString('\n')
	if err != nil {
		return "", 0, err
	}
	f := strings.Fields(line)
	if len(f) != 3 || f[1] != "blob" {
		return "", 0, fmt.Errorf("bad batch header: %s", line)
	}
	size, err := strconv.ParseInt(f[2], 10, 64)
	if err != nil {
		return "", 0, err
	}
	return f[0], size, nil
}

// gitArgs puts the safe options before every Git call. Replace refs
// and the commit-graph file are never read: both can make Git see
// other objects or other parents than the commits hold (spec 00 E-103).
// When objectGitDir is set, Git reads that bare candidate repository
// instead of root (objects.go).
func gitArgs(root string, args []string) []string {
	out := append([]string{}, gitSafe...)
	if objectGitDir != "" {
		return append(append(out, "--git-dir="+objectGitDir), args...)
	}
	return append(append(out, "-C", root), args...)
}

// gitSafe are the options every Git call starts with.
var gitSafe = []string{"--no-replace-objects", "-c",
	"core.commitGraph=false"}

func git(root string, args ...string) (string, error) {
	return gitInput(root, "", args...)
}

func gitQuiet(root string, args ...string) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(),
		gitTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", gitArgs(root, args)...)
	cmd.WaitDelay = waitDelay
	cmd.Env = safeEnv()
	err := cmd.Run()
	if err == nil {
		return true, nil
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) && ee.ExitCode() == 1 {
		return false, nil
	}
	return false, fmt.Errorf("git %s: %v",
		strings.Join(args, " "), err)
}

func gitInput(root, input string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(),
		gitTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", gitArgs(root, args)...)
	cmd.WaitDelay = waitDelay
	cmd.Env = safeEnv()
	if input != "" {
		cmd.Stdin = strings.NewReader(input)
	}
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("git %s failed: %v",
			strings.Join(args, " "), err)
	}
	return out.String(), nil
}
