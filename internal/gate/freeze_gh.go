// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"unicode/utf8"
)

// ghRead runs one gh read with the state timeout. Its output is
// capped while it is read, so a huge answer is never held in memory.
func ghRead(ctx context.Context, root string, args ...string) ([]byte, error) {
	bin, err := exec.LookPath(ghCommand)
	if err != nil {
		return nil, fmt.Errorf("the freeze cannot read GitHub: " +
			"gh is missing; no commit or push is made")
	}
	if !filepath.IsAbs(bin) {
		return nil, fmt.Errorf("the freeze cannot read GitHub: " +
			"gh path is relative; no commit or push is made")
	}
	if insideTool(root, bin) {
		return nil, fmt.Errorf("the freeze cannot read GitHub: " +
			"gh is inside the worktree or vault; no commit or push " +
			"is made")
	}
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = root
	cmd.WaitDelay = waitDelay
	cmd.Env = ghEnv()
	cw := &cappedWriter{max: MaxScanBytes}
	ew := &cappedWriter{max: 4096}
	cmd.Stdout = cw
	cmd.Stderr = ew
	err = cmd.Run()
	if cw.isOver() {
		return nil, fmt.Errorf("the freeze cannot read the state: " +
			"gh output is over the memory cap")
	}
	if err != nil {
		stderr := ""
		if ctx.Err() == nil {
			stderr = redactCreds(ew.text())
		}
		what := "gh"
		if len(args) > 0 {
			what = "gh " + args[0]
		}
		return nil, freezeFail(ctx, what, stderr)
	}
	return cw.bytes(), nil
}

// cappedWriter keeps at most max bytes and records an overflow.
type cappedWriter struct {
	mu   sync.Mutex
	buf  bytes.Buffer
	max  int
	over bool
}

func (w *cappedWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.over {
		return 0, fmt.Errorf("output over the cap")
	}
	room := w.max - w.buf.Len()
	if len(p) > room {
		w.over = true
		return 0, fmt.Errorf("output over the cap")
	}
	return w.buf.Write(p)
}

func (w *cappedWriter) isOver() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.over
}

func (w *cappedWriter) len() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.buf.Len()
}

func (w *cappedWriter) text() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.buf.String()
}

func (w *cappedWriter) bytes() []byte {
	w.mu.Lock()
	defer w.mu.Unlock()
	return append([]byte(nil), w.buf.Bytes()...)
}

// ghEnv is safeEnv without the variables that can point gh at
// another repository. The slug always comes from origin and --repo.
func ghEnv() []string {
	env := safeEnv()
	out := make([]string, 0, len(env))
	for _, kv := range env {
		name, _, _ := strings.Cut(kv, "=")
		switch strings.ToUpper(name) {
		case "GH_REPO", "GH_HOST", "GH_DEBUG":
			continue
		}
		out = append(out, kv)
	}
	return append(out, "GH_HOST=github.com")
}

// credsRE finds the userinfo part of a URL.
var credsRE = regexp.MustCompile(`://[^/@\s]+@`)

// redactCreds removes a user or token from a URL in a message.
func redactCreds(s string) string {
	return credsRE.ReplaceAllString(s, "://{REDACTED}@")
}

// freezeFail turns a failed read into the fail-closed refusal.
func freezeFail(ctx context.Context, what, stderr string) error {
	if ctx.Err() == context.DeadlineExceeded {
		return fmt.Errorf("the freeze cannot read GitHub: %s took "+
			"longer than %s; no commit or push is made", what,
			freezeTimeout)
	}
	line := firstLine(stderr)
	if line == "" {
		line = "the command failed"
	}
	return fmt.Errorf("the freeze cannot read GitHub: %s: %s; "+
		"no commit or push is made", what, line)
}

// firstLine trims one diagnostic line and caps its length safely on a
// UTF-8 rune boundary.
func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if n := strings.IndexByte(s, '\n'); n >= 0 {
		s = strings.TrimSpace(s[:n])
	}
	if len(s) > 240 {
		n := 240
		for n > 0 && !utf8.RuneStart(s[n]) {
			n--
		}
		s = s[:n]
	}
	return s
}

// parseFreezeRuns decodes the JSON array from gh run list.
func parseFreezeRuns(raw []byte) ([]ghRun, error) {
	var runs []ghRun
	if err := json.Unmarshal(raw, &runs); err != nil || runs == nil {
		return nil, fmt.Errorf("the freeze cannot read the heavy " +
			"runs: gh returned bad JSON")
	}
	return runs, nil
}

// parseFreezeIssues decodes the JSON array from gh issue list.
func parseFreezeIssues(raw []byte) ([]ghIssue, error) {
	var issues []ghIssue
	if err := json.Unmarshal(raw, &issues); err != nil ||
		issues == nil {
		return nil, fmt.Errorf("the freeze cannot read the issues: " +
			"gh returned bad JSON")
	}
	if len(issues) >= 100 {
		return nil, fmt.Errorf("the freeze cannot read every open " +
			"ci-failure issue; close the old ones first")
	}
	return issues, nil
}

// readFreezeRuns reads the heavy-workflow runs on main.
func readFreezeRuns(ctx context.Context, root string,
	st *freezeState) error {
	out, err := ghRead(ctx, root, "run", "list", "--repo", st.Repo,
		"--workflow", "heavy.yml", "--branch", "main", "--limit", "50",
		"--json", "databaseId,headSha,status,conclusion,createdAt,event")
	if err != nil {
		return err
	}
	runs, err := parseFreezeRuns(out)
	if err != nil {
		return err
	}
	st.Runs = runs
	return nil
}

// readFreezeIssues reads the open ci-failure issues.
func readFreezeIssues(ctx context.Context, root string,
	st *freezeState) error {
	out, err := ghRead(ctx, root, "issue", "list", "--repo", st.Repo,
		"--state", "open", "--label", "ci-failure", "--limit", "100",
		"--json", "number,title,state,labels")
	if err != nil {
		return err
	}
	issues, err := parseFreezeIssues(out)
	if err != nil {
		return err
	}
	st.Issues = issues
	return nil
}

// readFreezeGitHub reads runs and open ci-failure issues via the REST
// API when SSL_CERT_FILE is configured, or through gh otherwise.
func readFreezeGitHub(ctx context.Context, root string,
	st *freezeState) error {
	if cert := os.Getenv("SSL_CERT_FILE"); cert != "" {
		return readFreezeAPI(ctx, root, cert, st)
	}
	if err := readFreezeRuns(ctx, root, st); err != nil {
		return err
	}
	return readFreezeIssues(ctx, root, st)
}
