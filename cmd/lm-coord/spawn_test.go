// SPDX-License-Identifier: Apache-2.0
package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// helperEnv makes the test binary act as a harmless child program.
const helperEnv = "LM_COORD_SPAWN_HELPER"

func TestMain(m *testing.M) {
	if os.Getenv(helperEnv) == "1" {
		fmt.Println("spawned ok")
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// fakeServe makes serve run fn instead of a real listener, with a
// signal context the test controls.
func fakeServe(t *testing.T, fn func(context.Context) error) {
	t.Helper()
	oldServe, oldSig := serveFn, signalCtx
	t.Cleanup(func() { serveFn, signalCtx = oldServe, oldSig })
	signalCtx = func(ctx context.Context,
		_ ...os.Signal) (context.Context, context.CancelFunc) {
		return context.WithCancel(ctx)
	}
	serveFn = func(ctx context.Context, _ string,
		_ http.Handler) error {
		return fn(ctx)
	}
}

func TestServeIdleStops(t *testing.T) {
	fakeServe(t, func(ctx context.Context) error {
		<-ctx.Done()
		return nil
	})
	dir := t.TempDir()
	code, _, errs := runCmd("serve", "--root", dir, "--vault",
		filepath.Join(dir, "v"), "--idle", "20ms")
	if code != 0 || !strings.Contains(errs,
		"lm-coord: idle for 20ms, stopping") {
		t.Fatalf("code %d err %q", code, errs)
	}
}

func TestServeIdleNever(t *testing.T) {
	var hadDeadline bool
	fakeServe(t, func(ctx context.Context) error {
		_, hadDeadline = ctx.Deadline()
		return errors.New("stopped")
	})
	dir := t.TempDir()
	code, _, errs := runCmd("serve", "--root", dir, "--vault",
		filepath.Join(dir, "v"), "--idle", "0")
	if code != 1 || !strings.Contains(errs, "stopped") ||
		strings.Contains(errs, "idle for") || hadDeadline {
		t.Fatalf("code %d err %q", code, errs)
	}
}

func TestShortDurAndTick(t *testing.T) {
	for d, want := range map[time.Duration]string{
		2 * time.Hour: "2h", 90 * time.Minute: "90m",
		1500 * time.Millisecond: "1.5s"} {
		if got := shortDur(d); got != want {
			t.Errorf("shortDur(%s) = %q, want %q", d, got, want)
		}
	}
	for d, want := range map[time.Duration]time.Duration{
		2 * time.Hour: time.Minute, 20 * time.Second: 2 * time.Second,
		time.Nanosecond: time.Millisecond} {
		if got := idleTick(d); got != want {
			t.Errorf("idleTick(%s) = %s, want %s", d, got, want)
		}
	}
}

func TestMainRoot(t *testing.T) {
	base := t.TempDir()
	m := filepath.Join(base, "leviathan-meanders")
	for root, want := range map[string]string{
		m: m, filepath.Join(base, "leviathan-meanders-ann"): m,
		m + string(filepath.Separator): m} {
		got, err := mainRoot(root)
		if err != nil || got != want {
			t.Errorf("mainRoot(%q) = %q, %v; want %q", root, got,
				err, want)
		}
	}
	_, err := mainRoot(filepath.Join(base, "other"))
	if err == nil || !strings.Contains(err.Error(), "neither") {
		t.Fatalf("other root: %v", err)
	}
}

// fakeSpawn records what startServer would run.
func fakeSpawn(t *testing.T) *[]string {
	t.Helper()
	old := spawnFn
	t.Cleanup(func() { spawnFn = old })
	var got []string
	spawnFn = func(argv []string, log, dir string) error {
		got = append([]string{log, dir}, argv...)
		return nil
	}
	return &got
}

func TestStartServer(t *testing.T) {
	got := fakeSpawn(t)
	base := t.TempDir()
	m := filepath.Join(base, "leviathan-meanders")
	o := opts{root: filepath.Join(base, "leviathan-meanders-ann"),
		vault: filepath.Join(base, "vault"), addr: testAddr}
	if err := startServer(o); err != nil {
		t.Fatal(err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{filepath.Join(m, ".cache", "coord", "serve.log"),
		m, exe, "serve", "--root", m, "--vault", o.vault, "--addr",
		testAddr}
	if strings.Join(*got, "|") != strings.Join(want, "|") {
		t.Fatalf("got %q\nwant %q", *got, want)
	}
}

func TestStartServerErrors(t *testing.T) {
	fakeSpawn(t)
	oldAbs, oldExe := absFn, exeFn
	defer func() { absFn, exeFn = oldAbs, oldExe }()
	o := opts{root: filepath.Join(t.TempDir(), "leviathan-meanders"),
		vault: "v"}
	calls := 0
	absFn = func(p string) (string, error) {
		calls++
		if calls == 2 {
			return "", errors.New("no cwd")
		}
		return oldAbs(p)
	}
	if err := startServer(o); err == nil ||
		!strings.Contains(err.Error(), "cannot resolve --vault") {
		t.Fatalf("vault: %v", err)
	}
	absFn = func(string) (string, error) {
		return "", errors.New("no cwd")
	}
	if err := startServer(o); err == nil ||
		!strings.Contains(err.Error(), "cannot resolve --root") {
		t.Fatalf("root: %v", err)
	}
	absFn = oldAbs
	exeFn = func() (string, error) { return "", errors.New("gone") }
	if err := startServer(o); err == nil ||
		!strings.Contains(err.Error(), "cannot find the lm-coord") {
		t.Fatalf("exe: %v", err)
	}
}

// spawn starts the test binary as a detached helper child; its
// output lands in the log file.
func TestSpawnReal(t *testing.T) {
	t.Setenv(helperEnv, "1")
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	log := filepath.Join(dir, "logs", "serve.log")
	if err := spawn([]string{exe}, log, dir); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(20 * time.Second)
	for {
		data, err := os.ReadFile(log)
		if err == nil && strings.Contains(string(data), "spawned ok") {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("the child wrote nothing: %q %v", data, err)
		}
		time.Sleep(20 * time.Millisecond)
	}
	// Wait until the helper has let go of its log (Windows keeps an
	// open file), so the temp folder can be removed.
	for os.Remove(log) != nil {
		if time.Now().After(deadline) {
			t.Fatalf("the helper still holds %s", log)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestSpawnErrors(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "file")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	cases := []struct{ argv, log, want string }{
		{"x", filepath.Join(file, "a", "b.log"),
			"cannot make the log folder"},
		{"x", dir, "cannot open the log"},
		{filepath.Join(dir, "no-such-program"),
			filepath.Join(dir, "s.log"), "cannot start"},
	}
	for _, tc := range cases {
		err := spawn([]string{tc.argv}, tc.log, dir)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: %v, want %q", tc.log, err, tc.want)
		}
	}
}
