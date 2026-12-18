// SPDX-License-Identifier: Apache-2.0
package coord

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// maxStateBytes caps state.json: SaveState never writes more and
// LoadState never reads more. It is a variable only so a test can
// lower it.
var maxStateBytes int64 = 32 << 20

// removeFile deletes a half-written state temp file or token file
// after a failed write. It is a variable only so a test can make it
// fail.
var removeFile = os.Remove

// createTemp makes the temp file SaveState writes. It is a variable
// only so a test can make it fail.
var createTemp = os.CreateTemp

// syncCloser is the part of *os.File that writeAndClose needs.
type syncCloser interface {
	io.Writer
	Sync() error
	Close() error
}

// LoadState reads the board state from path. A missing file gives an
// empty state. Nil maps become empty maps.
func LoadState(path string) (State, error) {
	st := State{}
	data, err := readLimited(path, maxStateBytes)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		data = nil
	case err != nil:
		return State{}, fmt.Errorf("cannot read state file %s: %w; "+
			"fix: check the file and restart lm-coord serve", path, err)
	}
	if data != nil {
		if err := json.Unmarshal(data, &st); err != nil {
			return State{}, fmt.Errorf("state file %s is damaged: %v; "+
				"fix: move it aside and restart lm-coord serve",
				path, err)
		}
	}
	if st.Agents == nil {
		st.Agents = map[string]*Agent{}
	}
	if st.Locks == nil {
		st.Locks = map[string]*Lock{}
	}
	return st, nil
}

// readLimited reads at most limit bytes of path. A longer file is an
// error, so a huge file never fills the memory.
func readLimited(path string, limit int64) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	data, rerr := io.ReadAll(io.LimitReader(f, limit+1))
	if err := errors.Join(rerr, f.Close()); err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("file is larger than %d bytes", limit)
	}
	return data, nil
}

// SaveState writes st to path atomically: a temp file in the same
// folder, synced and closed, then renamed over path. The temp file is
// removed on any error. A state larger than maxStateBytes is refused
// before anything is written, so the file always loads again.
func SaveState(path string, st State) error {
	data, err := encodeState(st)
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("cannot make state folder %s: %w; fix: "+
			"check the folder permissions", dir, err)
	}
	f, err := createTemp(dir, "state-*.tmp")
	if err != nil {
		return fmt.Errorf("cannot make a temp file in %s: %w; fix: "+
			"check the folder permissions and free disk", dir, err)
	}
	stagePath := f.Name()
	err = writeAndClose(f, data)
	if err == nil {
		err = os.Rename(stagePath, path)
	}
	if err != nil {
		if rerr := removeFile(stagePath); rerr != nil &&
			!errors.Is(rerr, fs.ErrNotExist) {
			err = errors.Join(err, rerr)
		}
		return fmt.Errorf("cannot save state file %s: %w; fix: "+
			"check the folder permissions and free disk", path, err)
	}
	return nil
}

// encodeState encodes st as indented JSON, without HTML escaping
// (so "<" stays one byte), and refuses a result over maxStateBytes.
func encodeState(st State) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(st); err != nil {
		return nil, fmt.Errorf("cannot encode the board state: %w; "+
			"fix: report this bug", err)
	}
	if n := int64(buf.Len()); n > maxStateBytes {
		return nil, fmt.Errorf("board state would be %d bytes, over "+
			"the %d MiB limit; fix: finish or cancel tasks, or "+
			"shorten notes", n, maxStateBytes>>20)
	}
	return buf.Bytes(), nil
}

// writeAndClose writes data, syncs it to disk, and closes f. It
// always closes f and returns the first error.
func writeAndClose(f syncCloser, data []byte) error {
	_, err := f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}
