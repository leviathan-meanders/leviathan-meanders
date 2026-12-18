// SPDX-License-Identifier: Apache-2.0
package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"leviathan-meanders/internal/coord"
)

// fakeDoer answers every request with rep and err.
type fakeDoer struct {
	rep coord.Reply
	err error
}

func (f fakeDoer) Do(coord.Request) (coord.Reply, error) {
	return f.rep, f.err
}

// runCmd runs the command and returns code, stdout and stderr.
func runCmd(args ...string) (int, string, string) {
	var out, errb bytes.Buffer
	code := run(args, strings.NewReader(""), &out, &errb)
	return code, out.String(), errb.String()
}

func TestRunUsage(t *testing.T) {
	tests := []struct {
		args []string
		code int
		out  string
		err  string
	}{
		{nil, 2, "Usage:", ""},
		{[]string{"help"}, 0, "Usage:", ""},
		{[]string{"nope"}, 2, "", "unknown command"},
		{[]string{"serve", "--bad"}, 2, "", "flag provided"},
		{[]string{"serve", "--coordinator", ""}, 2, "",
			"--coordinator is required"},
		{[]string{"serve", "--coordinator", "a,,b"}, 2, "",
			"bad coordinator name"},
		{[]string{"serve", "--coordinator", "A"}, 2, "",
			"bad coordinator name"},
		{[]string{"serve", "--idle", "-1s"}, 2, "", "negative"},
		{[]string{"mcp", "--agent", "a", "x"}, 2, "",
			"unexpected argument"},
	}
	for _, tc := range tests {
		code, out, errs := runCmd(tc.args...)
		if code != tc.code || !strings.Contains(out, tc.out) ||
			!strings.Contains(errs, tc.err) {
			t.Fatalf("%v: code %d out %q err %q", tc.args, code,
				out, errs)
		}
	}
}

func TestParseDefaults(t *testing.T) {
	t.Setenv("LM_COORD_ADDR", "127.0.0.1:9999")
	o, err := parse("mcp", []string{"--agent", "a", "--root", "r"},
		"agent", io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join("r", "..", "leviathan-meanders-vault")
	if o.addr != "127.0.0.1:9999" || o.vault != want {
		t.Fatalf("got %+v", o)
	}
	t.Setenv("LM_COORD_ADDR", "")
	o, err = parse("mcp", []string{"--agent", "a"}, "agent",
		io.Discard)
	if err != nil || o.addr != coord.DefaultAddr || o.idle != 0 {
		t.Fatalf("got %+v %v", o, err)
	}
}

func TestServe(t *testing.T) {
	dir := t.TempDir()
	oldServe, oldSig := serveFn, signalCtx
	defer func() { serveFn, signalCtx = oldServe, oldSig }()
	signalCtx = func(ctx context.Context,
		_ ...os.Signal) (context.Context, context.CancelFunc) {
		return context.WithCancel(ctx)
	}
	vault := filepath.Join(dir, "vault")
	var gotAddr string
	serveFn = func(_ context.Context, addr string,
		h http.Handler) error {
		gotAddr = addr
		got, err := postCoord(vault, addr, h,
			`{"op":"register","agent":"boss","tool":"claude"}`)
		if err != nil {
			return err
		}
		if !strings.Contains(got, `"ok":true`) {
			return errors.New("register failed: " + got)
		}
		return nil
	}
	code, _, errs := runCmd("serve", "--coordinator", "boss",
		"--root", dir, "--vault", vault, "--addr", testAddr)
	if code != 0 || gotAddr != testAddr {
		t.Fatalf("code %d addr %q err %q", code, gotAddr, errs)
	}
	tok := filepath.Join(vault, "coord", "token")
	if _, err := os.Stat(tok); err != nil {
		t.Fatalf("token not created: %v", err)
	}
	st := filepath.Join(vault, "coord", "state.json")
	if _, err := os.Stat(st); err != nil {
		t.Fatalf("state not saved: %v", err)
	}
	old := filepath.Join(dir, ".cache", "coord", "state.json")
	if _, err := os.Stat(old); err == nil {
		t.Fatal("state saved in the cache, where the prune deletes it")
	}
	serveFn = func(context.Context, string, http.Handler) error {
		return errors.New("port busy")
	}
	code, _, errs = runCmd("serve", "--coordinator", "boss",
		"--root", dir, "--vault", vault)
	if code != 1 || !strings.Contains(errs, "port busy") {
		t.Fatalf("code %d err %q", code, errs)
	}
}

const testAddr = "127.0.0.1:7790"

// postCoord sends one JSON board request through h with the vault token.
func postCoord(vault, addr string, h http.Handler,
	body string) (string, error) {
	tok, err := os.ReadFile(filepath.Join(vault, "coord", "token"))
	if err != nil {
		return "", err
	}
	req := httptest.NewRequest(http.MethodPost, "http://"+addr+"/coord",
		strings.NewReader(body))
	req.Header.Set("Authorization",
		"Bearer "+strings.TrimSpace(string(tok)))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		return "", errors.New("coord failed: " + rec.Body.String())
	}
	return rec.Body.String(), nil
}

func TestServeBadFiles(t *testing.T) {
	dir := t.TempDir()
	vault := filepath.Join(dir, "vault")
	tok := filepath.Join(vault, "coord", "token")
	writeFile(t, tok, "not hex")
	code, _, errs := runCmd("serve", "--coordinator", "boss",
		"--root", dir, "--vault", vault)
	if code != 1 || !strings.Contains(errs, "damaged") {
		t.Fatalf("code %d err %q", code, errs)
	}
	writeFile(t, tok, strings.Repeat("ab", 32))
	writeFile(t, filepath.Join(vault, "coord", "state.json"),
		"{bad")
	code, _, errs = runCmd("serve", "--coordinator", "boss",
		"--root", dir, "--vault", vault)
	if code != 1 || !strings.Contains(errs, "damaged") {
		t.Fatalf("code %d err %q", code, errs)
	}
}

func writeFile(t *testing.T, p, s string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(s), 0o600); err != nil {
		t.Fatal(err)
	}
}

// vaultWithToken makes a vault holding a valid token.
func vaultWithToken(t *testing.T) string {
	t.Helper()
	vault := t.TempDir()
	writeFile(t, filepath.Join(vault, "coord", "token"),
		strings.Repeat("cd", 32))
	return vault
}

func TestParseServeDefaults(t *testing.T) {
	o, err := parse("serve", nil, "coordinator", io.Discard)
	if err != nil || o.name != coord.DefaultCoordinators ||
		o.idle != 2*time.Hour {
		t.Fatalf("got %+v %v", o, err)
	}
}

func TestMCP(t *testing.T) {
	oldMCP := mcpFn
	defer func() { mcpFn = oldMCP }()
	var gotAgent string
	var got coord.Doer
	mcpFn = func(_ io.Reader, _ io.Writer, d coord.Doer,
		agent string) error {
		gotAgent, got = agent, d
		return nil
	}
	vault := vaultWithToken(t)
	code, _, errs := runCmd("mcp", "--agent", "ann", "--vault",
		vault, "--addr", testAddr)
	if code != 0 || gotAgent != "ann" {
		t.Fatalf("code %d agent %q err %q", code, gotAgent, errs)
	}
	c, ok := got.(*coord.Client)
	if !ok || c.Addr != testAddr || c.Start == nil ||
		c.Reload == nil {
		t.Fatalf("got %#v", got)
	}
	tok, err := c.Reload()
	if err != nil || tok != strings.Repeat("cd", 32) {
		t.Fatalf("token %q %v", tok, err)
	}
	if err := c.Start(); err == nil ||
		!strings.Contains(err.Error(), "neither") {
		t.Fatalf("start from a temp root: %v", err)
	}
	mcpFn = func(io.Reader, io.Writer, coord.Doer, string) error {
		return errors.New("stdin closed")
	}
	code, _, errs = runCmd("mcp", "--agent", "ann")
	if code != 1 || !strings.Contains(errs, "stdin closed") {
		t.Fatalf("code %d err %q", code, errs)
	}
}

func TestClientToken(t *testing.T) {
	_, err := clientToken(opts{vault: t.TempDir()})
	if !errors.Is(err, fs.ErrNotExist) ||
		!strings.Contains(err.Error(), "lm-coord serve first") {
		t.Fatalf("missing token: %v", err)
	}
	_, err = clientToken(opts{vault: "bad\x00dir"})
	if err == nil || errors.Is(err, fs.ErrNotExist) ||
		!strings.Contains(err.Error(), "cannot read") {
		t.Fatalf("bad vault: %v", err)
	}
}

func TestNewDoerDefault(t *testing.T) {
	c, ok := newDoer(opts{addr: "127.0.0.1:1"}).(*coord.Client)
	if !ok || c.Addr != "127.0.0.1:1" || c.Token != "" {
		t.Fatalf("got %#v", c)
	}
}

func TestVerifyStagedCmd(t *testing.T) {
	oldDoer, oldGit := newDoer, gitFn
	defer func() { newDoer, gitFn = oldDoer, oldGit }()
	view := &coord.View{
		Locks: map[string]coord.Lock{
			coord.LockCommit: {Holder: "ann"}},
		Tasks: []coord.Task{{ID: "T1", State: coord.StateClaimed,
			Owner: "ann", Paths: []string{"a.go"}}},
	}
	gitFn = func(_ string, args ...string) ([]byte, error) {
		if args[0] == "diff" && args[1] == "--cached" {
			return []byte("a.go\x00"), nil
		}
		return nil, nil
	}
	tests := []struct {
		name string
		d    fakeDoer
		code int
		out  string
		err  string
	}{
		{"ok", fakeDoer{rep: coord.Reply{OK: true, Board: view}},
			0, "verify-staged: OK", ""},
		{"down", fakeDoer{err: errors.New("cannot reach")},
			1, "", "cannot reach"},
		{"refused", fakeDoer{rep: coord.Reply{Error: "not reg"}},
			1, "", "not reg"},
		{"no lock", fakeDoer{rep: coord.Reply{OK: true,
			Board: &coord.View{}}}, 1, "", "commit lock"},
	}
	vault := vaultWithToken(t)
	for _, tc := range tests {
		d := tc.d
		newDoer = func(opts) coord.Doer { return d }
		code, out, errs := runCmd("verify-staged", "--agent", "ann",
			"--vault", vault)
		if code != tc.code || !strings.Contains(out, tc.out) ||
			!strings.Contains(errs, tc.err) {
			t.Fatalf("%s: code %d out %q err %q", tc.name, code,
				out, errs)
		}
	}
	newDoer = oldDoer
	code, _, errs := runCmd("verify-staged", "--agent", "ann",
		"--vault", t.TempDir())
	if code != 1 || !strings.Contains(errs, "cannot start by itself") {
		t.Fatalf("code %d err %q", code, errs)
	}
}

func TestServeRefusesClone(t *testing.T) {
	clone := filepath.Join(t.TempDir(), "leviathan-meanders-ann")
	code, _, errs := runCmd("serve", "--coordinator", "boss",
		"--root", clone+string(filepath.Separator))
	if code != 1 || !strings.Contains(errs,
		"run lm-coord serve in the main checkout") {
		t.Fatalf("code %d err %q", code, errs)
	}
	if _, err := os.Stat(filepath.Join(clone, ".cache")); err == nil {
		t.Fatal("serve wrote state inside a clone")
	}
	oldAbs := absFn
	defer func() { absFn = oldAbs }()
	absFn = func(string) (string, error) {
		return "", errors.New("no cwd")
	}
	code, _, errs = runCmd("serve", "--coordinator", "boss")
	if code != 1 || !strings.Contains(errs, "cannot resolve --root") {
		t.Fatalf("code %d err %q", code, errs)
	}
}

func TestUsageText(t *testing.T) {
	for _, want := range []string{"--root DIR", "--vault DIR",
		"--addr HOST:PORT", "$LM_COORD_ADDR", "LM_COORD_ADDR ",
		"Exit codes:", "0  ok", "1  refused or failed",
		"2  usage error"} {
		if !strings.Contains(usage, want) {
			t.Fatalf("usage lacks %q", want)
		}
	}
}
