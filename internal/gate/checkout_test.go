// Copyright 2026 The Leviathan Meanders Authors.
// SPDX-License-Identifier: Apache-2.0

package gate

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var (
	jobKeyRE   = regexp.MustCompile(`(?m)^  [A-Za-z0-9_-]+:\n`)
	jobReadsRE = regexp.MustCompile(
		`go (run|test|vet)|gofmt|"\$BASH" scripts/|codeql-action/init`)
)

const sha256Checkout = "        run: |\n" +
	"          git init -q --object-format=sha256 .\n" +
	"          git remote add origin \"$REPO_URL\"\n" +
	"          git fetch -q --no-tags "

// reportCheckout is the one full-history checkout, allowed only in the
// heavy report job, which needs main's history for E-88.
const reportCheckout = sha256Checkout + "origin \"$GITHUB_SHA\" main\n" +
	"          git checkout -q --detach \"$GITHUB_SHA\"\n"

// workflowJobs splits a workflow into the text of each job.
func workflowJobs(s string) []string {
	_, body, ok := strings.Cut(s, "\njobs:\n")
	if !ok {
		return nil
	}
	idx := jobKeyRE.FindAllStringIndex(body, -1)
	jobs := make([]string, 0, len(idx))
	for i, m := range idx {
		end := len(body)
		if i+1 < len(idx) {
			end = idx[i+1][0]
		}
		jobs = append(jobs, body[m[0]:end])
	}
	return jobs
}

// TC-123, E-66: the repository uses SHA-256 object names, which
// actions/checkout cannot fetch. Each job that reads repository files
// first checks out with plain git; the published Scorecard job, which
// allows no run step, reads through the GitHub API instead.
func TestWorkflowsCheckOutSHA256(t *testing.T) {
	t.Parallel()
	files, err := filepath.Glob(filepath.Join("..", "..", ".github",
		"workflows", "*.yml"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no workflows: %v", err)
	}
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		s := string(data)
		if strings.Contains(s, "uses: actions/checkout@") {
			t.Errorf("%s uses actions/checkout", f)
		}
		if len(workflowJobs(s)) == 0 {
			t.Errorf("%s: no jobs found", f)
		}
		checkGoVersionPins(t, f, s)
		for _, job := range workflowJobs(s) {
			if msg := workflowJobProblem(job); msg != "" {
				t.Errorf("%s: %s", f, msg)
			}
		}
	}
}

// checkGoVersionPins requires every setup-go version to equal the
// go.mod toolchain line (E-67), so CI never needs a toolchain
// download that the offline gate build cannot make.
func checkGoVersionPins(t *testing.T, f, s string) {
	t.Helper()
	mod, err := os.ReadFile(filepath.Join("..", "..", "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?m)^toolchain go(\S+)$`).FindSubmatch(mod)
	if m == nil {
		t.Fatal("go.mod has no toolchain line")
	}
	want := "go-version: '" + string(m[1]) + "'"
	for _, line := range strings.Split(s, "\n") {
		if strings.Contains(line, "go-version") &&
			strings.TrimSpace(line) != want {
			t.Errorf("%s: %q, want %q", f, strings.TrimSpace(line), want)
		}
	}
}

// workflowJobProblem names what is wrong with one job, or "".
func workflowJobProblem(job string) string {
	name := strings.TrimSpace(strings.SplitN(job, "\n", 2)[0])
	if strings.Contains(job, "scorecard-action") {
		if strings.Contains(job, "run:") {
			return name + " a published Scorecard job has a run step"
		}
		return ""
	}
	if !jobReadsRE.MatchString(job) {
		return ""
	}
	_, steps, _ := strings.Cut(job, "    steps:\n")
	first := strings.Index(steps, "      - ")
	if first < 0 {
		return name + " no steps"
	}
	step := steps[first:]
	if next := strings.Index(step[1:], "\n      - "); next >= 0 {
		step = step[:next+2]
	}
	// Only the report job may fetch full history and detach the exact
	// commit by name (E-88); every other job fetches shallow.
	if name == "report:" && strings.Contains(step, reportCheckout) {
		return ""
	}
	if !strings.Contains(step, sha256Checkout+"--depth=") ||
		!strings.Contains(step, `origin "$GITHUB_SHA"`) ||
		!strings.Contains(step, "git checkout -q --detach FETCH_HEAD") {
		return name + " the first step is not the SHA-256 checkout"
	}
	return ""
}

// TC-123: the job checks fail a reading job with no checkout and a
// Scorecard job with a run step.
func TestWorkflowJobCheckRefuses(t *testing.T) {
	t.Parallel()
	for _, job := range []string{
		"  build:\n    steps:\n      - name: Test\n" +
			"        run: go test ./...\n",
		"  sc:\n    steps:\n      - name: X\n        run: echo\n" +
			"      - uses: ossf/scorecard-action@abc\n",
		"  report:\n    steps:\n      - name: C\n" + sha256Checkout +
			"origin \"$GITHUB_SHA\" main\n" +
			"          git checkout -q --detach main\n" +
			"      - run: \"$BASH\" scripts/x.sh\n",
		// The full-history form is refused outside the report job.
		"  build:\n    steps:\n      - name: C\n" + reportCheckout +
			"      - run: \"$BASH\" scripts/x.sh\n",
	} {
		if workflowJobProblem(job) == "" {
			t.Errorf("job passed:\n%s", job)
		}
	}
	ok := "  report:\n    steps:\n      - name: C\n" + reportCheckout +
		"      - run: \"$BASH\" scripts/x.sh\n"
	if p := workflowJobProblem(ok); p != "" {
		t.Errorf("report job refused: %s", p)
	}
}
