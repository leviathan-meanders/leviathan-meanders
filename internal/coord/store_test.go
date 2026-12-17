// SPDX-License-Identifier: Apache-2.0
package coord

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLoadStateMissing(t *testing.T) {
	st, err := LoadState(filepath.Join(t.TempDir(), "no", "s.json"))
	if err != nil {
		t.Fatal(err)
	}
	if st.Agents == nil || st.Locks == nil || len(st.Tasks) != 0 {
		t.Fatalf("want empty state with maps, got %+v", st)
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "coord", "state.json")
	at := time.Date(2026, 12, 15, 1, 2, 3, 0, time.UTC)
	in := State{
		Agents: map[string]*Agent{"a": {Name: "a", Tool: "claude",
			Seen: at}},
		Tasks: []*Task{{ID: "T1", Title: "x", State: StateOpen}},
		Locks: map[string]*Lock{LockCommit: {Holder: "a", Lease: at,
			Dur: CommitLease}},
		NextID: 2,
	}
	if err := SaveState(path, in); err != nil {
		t.Fatal(err)
	}
	if err := SaveState(path, in); err != nil {
		t.Fatalf("second save over the file: %v", err)
	}
	out, err := LoadState(path)
	if err != nil {
		t.Fatal(err)
	}
	if out.NextID != 2 || out.Agents["a"].Tool != "claude" ||
		out.Tasks[0].ID != "T1" ||
		out.Locks[LockCommit].Dur != CommitLease {
		t.Fatalf("round trip lost data: %+v", out)
	}
	left, err := filepath.Glob(filepath.Join(filepath.Dir(path),
		"*.tmp"))
	if err != nil || len(left) != 0 {
		t.Fatalf("temp files left: %v %v", left, err)
	}
}

func TestLoadStateNilMaps(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.json")
	if err := os.WriteFile(path, []byte(`{"next_id":3}`),
		0o600); err != nil {
		t.Fatal(err)
	}
	st, err := LoadState(path)
	if err != nil || st.Agents == nil || st.Locks == nil ||
		st.NextID != 3 {
		t.Fatalf("got %+v, %v", st, err)
	}
}

func TestLoadStateErrors(t *testing.T) {
	dir := t.TempDir()
	bad := filepath.Join(dir, "bad.json")
	big := filepath.Join(dir, "big.json")
	for p, body := range map[string]string{bad: "{not json",
		big: strings.Repeat(" ", 40)} {
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	old := maxStateBytes
	maxStateBytes = 32
	t.Cleanup(func() { maxStateBytes = old })
	cases := []struct{ name, path, want string }{
		{"damaged", bad, "is damaged"},
		{"too big", big, "cannot read state file"},
		{"bad name", filepath.Join(dir, "a\x00b"),
			"cannot read state file"},
		{"folder", dir, "state file"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := LoadState(c.path)
			if err == nil || !strings.Contains(err.Error(), c.want) ||
				!strings.Contains(err.Error(), "fix:") {
				t.Fatalf("got %v, want %q", err, c.want)
			}
		})
	}
}

func TestSaveStateErrors(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "file")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	full := filepath.Join(dir, "full")
	if err := os.MkdirAll(filepath.Join(full, "child"),
		0o700); err != nil {
		t.Fatal(err)
	}
	future := State{Agents: map[string]*Agent{"a": {
		Seen: time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC)}}}
	cases := []struct {
		name, path, want string
		st               State
	}{
		{"encode", filepath.Join(dir, "s.json"), "cannot encode",
			future},
		{"mkdir", filepath.Join(file, "s.json"), "cannot make state",
			State{}},
		{"rename", full, "cannot save state", State{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := SaveState(c.path, c.st)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("got %v, want %q", err, c.want)
			}
		})
	}
	left, err := filepath.Glob(filepath.Join(dir, "*.tmp"))
	if err != nil || len(left) != 0 {
		t.Fatalf("temp files left: %v %v", left, err)
	}
}

func TestSaveStateTempFailures(t *testing.T) {
	dir := t.TempDir()
	full := filepath.Join(dir, "full")
	if err := os.MkdirAll(filepath.Join(full, "child"),
		0o700); err != nil {
		t.Fatal(err)
	}
	closedDir := func(string, string) (*os.File, error) {
		f, err := os.Open(full)
		if err != nil {
			return nil, err
		}
		return f, f.Close()
	}
	failing := func(string, string) (*os.File, error) {
		return nil, errors.New("no space")
	}
	cases := []struct {
		name string
		fn   func(string, string) (*os.File, error)
		want string
	}{
		{"create", failing, "cannot make a temp file"},
		{"write and remove", closedDir, "cannot save state"},
	}
	old := createTemp
	t.Cleanup(func() { createTemp = old })
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			createTemp = c.fn
			err := SaveState(filepath.Join(dir, "s.json"), State{})
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("got %v, want %q", err, c.want)
			}
		})
	}
}

// fakeFile fails at one step of writeAndClose.
type fakeFile struct{ wErr, sErr, cErr error }

func (f *fakeFile) Write(p []byte) (int, error) { return len(p), f.wErr }
func (f *fakeFile) Sync() error                 { return f.sErr }
func (f *fakeFile) Close() error                { return f.cErr }

func TestWriteAndClose(t *testing.T) {
	w, s, c := errors.New("w"), errors.New("s"), errors.New("c")
	cases := []struct {
		f    *fakeFile
		want error
	}{
		{&fakeFile{}, nil},
		{&fakeFile{wErr: w, cErr: c}, w},
		{&fakeFile{sErr: s, cErr: c}, s},
		{&fakeFile{cErr: c}, c},
	}
	for i, tc := range cases {
		if got := writeAndClose(tc.f, []byte("x")); got != tc.want {
			t.Errorf("case %d: got %v, want %v", i, got, tc.want)
		}
	}
}

// TestEncodeStateExactLimit accepts a state of exactly maxStateBytes
// and refuses one byte less of room (issue #20 mutation boundary).
func TestEncodeStateExactLimit(t *testing.T) {
	data, err := encodeState(State{})
	if err != nil {
		t.Fatal(err)
	}
	old := maxStateBytes
	t.Cleanup(func() { maxStateBytes = old })
	maxStateBytes = int64(len(data))
	if _, err := encodeState(State{}); err != nil {
		t.Fatalf("exact size refused: %v", err)
	}
	maxStateBytes = int64(len(data)) - 1
	if _, err := encodeState(State{}); err == nil {
		t.Fatal("one byte over the limit was accepted")
	}
}

// TestSaveStateRemoveError keeps a failed temp-file removal in the
// error, but not a temp file that is already gone (issue #20).
func TestSaveStateRemoveError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.json")
	// A folder with a file in it at path makes the rename fail.
	if err := os.MkdirAll(filepath.Join(path, "x"), 0o700); err != nil {
		t.Fatal(err)
	}
	old := removeFile
	t.Cleanup(func() { removeFile = old })
	removeFile = func(string) error { return errors.New("remove broke") }
	err := SaveState(path, State{})
	if err == nil || !strings.Contains(err.Error(), "remove broke") {
		t.Fatalf("remove error lost: %v", err)
	}
	removeFile = func(string) error { return os.ErrNotExist }
	err = SaveState(path, State{})
	if err == nil || strings.Contains(err.Error(), "does not exist") {
		t.Fatalf("a gone temp file must not be reported: %v", err)
	}
}
