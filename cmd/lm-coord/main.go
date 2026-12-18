// SPDX-License-Identifier: Apache-2.0

// Command lm-coord is the local agent coordination server (spec 00
// §3.14). It serves the board, runs an MCP front for one agent, and
// checks the staged tree before a commit. It never ships.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"leviathan-meanders/internal/coord"
)

// Package variables so tests can replace the slow or global parts.
var (
	serveFn   = coord.Serve
	signalCtx = signal.NotifyContext
	mcpFn     = coord.ServeMCP
	gitFn     = coord.GitRunner(coord.DefaultGit)
	absFn     = filepath.Abs
	exeFn     = os.Executable
	spawnFn   = spawn
	newDoer   = func(o opts) coord.Doer {
		return &coord.Client{Addr: o.addr,
			Reload: func() (string, error) { return clientToken(o) },
			Start:  func() error { return startServer(o) }}
	}
)

const usage = `lm-coord: the local agent coordination board.

Usage:
  lm-coord serve [--coordinator LIST] [--idle D]
                       start the board server (main checkout only,
                       never a clone)
  lm-coord mcp --agent NAME           MCP front on stdin/stdout
  lm-coord verify-staged --agent NAME check the staged tree in your
                                      own clone
  lm-coord help                       show this text

Common flags:
  --root DIR       repository root (default ".")
  --vault DIR      vault folder (default ROOT/../leviathan-meanders-vault)
  --addr HOST:PORT board address (default $LM_COORD_ADDR, else
                   127.0.0.1:7790; must be a loopback IP)

Serve flags:
  --coordinator LIST  comma-separated coordinator order (default
                      claude,opencode,codex,gemini,deepseek); the
                      first agent seen in the last 20 minutes leads
  --idle D            stop after D with no agent call (default 2h;
                      0 means never)

Automatic start: mcp and verify-staged start the board by themselves
when it is not running (in the main checkout next to the clone), so
no agent needs a command line.

Environment:
  LM_COORD_ADDR    board address used when --addr is not given

Exit codes:
  0  ok
  1  refused or failed (the message names the fix)
  2  usage error (unknown command, bad or missing flag)
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// opts are the parsed flags of one subcommand.
type opts struct {
	root, vault, addr, name string
	idle                    time.Duration
}

// run is the whole command; it returns the exit code.
func run(args []string, stdin io.Reader, stdout,
	stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stdout, usage)
		return 2
	}
	switch args[0] {
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usage)
		return 0
	case "serve":
		return withOpts(args, "coordinator", stderr, func(o opts) error {
			return serve(o, stderr)
		})
	case "mcp":
		return withOpts(args, "agent", stderr, func(o opts) error {
			return mcpFn(stdin, stdout, newDoer(o), o.name)
		})
	case "verify-staged":
		return withOpts(args, "agent", stderr, func(o opts) error {
			if err := verify(o); err != nil {
				return err
			}
			fmt.Fprintln(stdout, "verify-staged: OK")
			return nil
		})
	}
	fmt.Fprintf(stderr, "lm-coord: unknown command %q; fix: run "+
		"lm-coord help\n", args[0])
	return 2
}

// withOpts parses the flags of args[0], then runs fn. Bad flags
// exit 2; an error from fn is printed and exits 1.
func withOpts(args []string, nameFlag string, stderr io.Writer,
	fn func(opts) error) int {
	o, err := parse(args[0], args[1:], nameFlag, stderr)
	if err != nil {
		fmt.Fprintf(stderr, "lm-coord %s: %v\n", args[0], err)
		return 2
	}
	if err := fn(o); err != nil {
		fmt.Fprintf(stderr, "lm-coord %s: %v\n", args[0], err)
		return 1
	}
	return 0
}

// parse reads the common flags plus the one name flag; serve also
// reads --idle and has a default coordinator order.
func parse(cmd string, args []string, nameFlag string,
	stderr io.Writer) (opts, error) {
	var o opts
	fl := flag.NewFlagSet("lm-coord "+cmd, flag.ContinueOnError)
	fl.SetOutput(stderr)
	defAddr := os.Getenv("LM_COORD_ADDR")
	if defAddr == "" {
		defAddr = coord.DefaultAddr
	}
	defName := ""
	if cmd == "serve" {
		defName = coord.DefaultCoordinators
		fl.DurationVar(&o.idle, "idle", defaultIdle, "idle stop")
	}
	fl.StringVar(&o.root, "root", ".", "repository root")
	fl.StringVar(&o.vault, "vault", "", "vault folder")
	fl.StringVar(&o.addr, "addr", defAddr, "board address")
	fl.StringVar(&o.name, nameFlag, defName, "agent name")
	if err := fl.Parse(args); err != nil {
		return o, err
	}
	if err := checkOpts(fl, nameFlag, o); err != nil {
		return o, err
	}
	if o.vault == "" {
		o.vault = filepath.Join(o.root, "..",
			"leviathan-meanders-vault")
	}
	return o, nil
}

// defaultIdle is how long serve waits with no agent call.
const defaultIdle = 2 * time.Hour

// agentRE is the agent name pattern the board uses.
var agentRE = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,31}$`)

// checkOpts refuses extra arguments, a missing name, a bad
// coordinator list, and a negative idle time.
func checkOpts(fl *flag.FlagSet, nameFlag string, o opts) error {
	if fl.NArg() > 0 {
		return fmt.Errorf("unexpected argument %q; fix: run "+
			"lm-coord help", fl.Arg(0))
	}
	if o.name == "" {
		return fmt.Errorf("--%s is required; fix: pass "+
			"--%s NAME", nameFlag, nameFlag)
	}
	if o.idle < 0 {
		return fmt.Errorf("--idle %s is negative; fix: pass a "+
			"time such as 2h, or 0 for never", o.idle)
	}
	if nameFlag != "coordinator" {
		return nil
	}
	for _, n := range strings.Split(o.name, ",") {
		if !agentRE.MatchString(n) {
			return fmt.Errorf("bad coordinator name %q in %q; fix: "+
				"use agent names such as claude,opencode, joined "+
				"by commas with no spaces", n, o.name)
		}
	}
	return nil
}

// tokenPath is where the board's bearer token lives.
func tokenPath(o opts) string {
	return filepath.Join(o.vault, "coord", "token")
}

// statePath is where the board keeps its state: in the vault next to
// the token, so the 7-day cache prune can never delete it.
func statePath(o opts) string {
	return filepath.Join(o.vault, "coord", "state.json")
}

// clonePrefix starts the folder name of every agent clone; mainName
// is the main checkout's folder name.
const (
	clonePrefix = "leviathan-meanders-"
	mainName    = "leviathan-meanders"
)

// checkMainCheckout refuses a root that is an agent clone: the board
// and its state live only in the main checkout.
func checkMainCheckout(root string) error {
	abs, err := absFn(root)
	if err != nil {
		return fmt.Errorf("cannot resolve --root %s: %v; fix: pass "+
			"the main checkout folder with --root", root, err)
	}
	base := filepath.Base(filepath.Clean(abs))
	if strings.HasPrefix(base, clonePrefix) {
		return fmt.Errorf("%s is an agent clone; run lm-coord serve "+
			"in the main checkout", base)
	}
	return nil
}

// serve loads the token and state and runs the server until an
// interrupt arrives or the board has been idle for --idle.
func serve(o opts, stderr io.Writer) error {
	if err := checkMainCheckout(o.root); err != nil {
		return err
	}
	token, err := coord.LoadOrCreateToken(tokenPath(o))
	if err != nil {
		return err
	}
	sp := statePath(o)
	st, err := coord.LoadState(sp)
	if err != nil {
		return err
	}
	save := func(s coord.State) error {
		return coord.SaveState(sp, s)
	}
	b := coord.NewBoard(st, o.name, runtime.NumCPU(), time.Now, save)
	b.SetTestProof(stampProof(o.root, o.vault))
	ctx, stop := signalCtx(context.Background(), os.Interrupt)
	defer stop()
	if o.idle == 0 {
		return serveFn(ctx, o.addr, coord.NewHandler(b, token, o.addr))
	}
	w := coord.NewIdleWatch(o.idle, time.Now)
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	tick := time.NewTicker(idleTick(o.idle))
	defer tick.Stop()
	done := make(chan struct{})
	go func() {
		defer close(done)
		if w.Run(ctx, tick.C) {
			fmt.Fprintf(stderr, "lm-coord: idle for %s, stopping\n",
				shortDur(o.idle))
			cancel()
		}
	}()
	err = serveFn(ctx, o.addr, w.Handler(b, token, o.addr))
	cancel()
	<-done
	return err
}

// idleTick is how often serve checks the idle clock: a tenth of the
// idle time, at most one minute.
func idleTick(idle time.Duration) time.Duration {
	return max(min(idle/10, time.Minute), time.Millisecond)
}

// shortDur writes 2h for two hours and 90m for 90 minutes.
func shortDur(d time.Duration) string {
	switch {
	case d%time.Hour == 0:
		return fmt.Sprintf("%dh", d/time.Hour)
	case d%time.Minute == 0:
		return fmt.Sprintf("%dm", d/time.Minute)
	}
	return d.String()
}

// clientToken reads the token a running server created. It never
// creates one, so a client cannot start before the server. A
// missing file wraps fs.ErrNotExist, which tells the client to
// start the server.
func clientToken(o opts) (string, error) {
	p := tokenPath(o)
	if _, err := os.Stat(p); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return "", fmt.Errorf("no token file at %s (%w); fix: "+
				"start lm-coord serve first", p, err)
		}
		return "", fmt.Errorf("cannot read the token file %s: %v; "+
			"fix: check its permissions", p, err)
	}
	return coord.LoadOrCreateToken(p)
}

// verify fetches the board and checks the staged tree.
func verify(o opts) error {
	rep, err := newDoer(o).Do(coord.Request{
		Op: "board", Agent: o.name})
	if err != nil {
		return err
	}
	if !rep.OK || rep.Board == nil {
		return fmt.Errorf("lm-coord refused the board request: %s; "+
			"fix: register first", rep.Error)
	}
	return coord.VerifyStaged(o.root, o.name, *rep.Board, gitFn)
}
