// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// The pinned official Go run writes go test -json. That stream, not a
// text pattern, is the authority on skipped Go tests: every skip,
// whatever its receiver name or form, is one "skip" event with a test
// name. Every package must run at least one test: a package with no
// test files (a "skip" with no test name, or a "pass" with no test run
// in coverage mode), a TestMain that exits early, and a test file with
// no Test function are refused. Test code is code: a test written to
// print forged result lines is out of reach of any stream reader and
// is caught by review (spec 00 3.4.1 Known limits).

const (
	// maxGoTestJSON caps the whole stream: 64,000,000 bytes.
	maxGoTestJSON = 64_000_000
	// maxGoTestLine caps one event line: 16,000,000 bytes.
	maxGoTestLine = 16_000_000
)

// goTestEvent is the part of one go test -json event the gate reads.
type goTestEvent struct {
	Action     string
	Package    string
	ImportPath string
	Test       string
	Output     string
}

// GoTestRun is what the official run reported.
type GoTestRun struct {
	// Skipped names each skipped test as "package TestName".
	Skipped []string
	// Failed names each failed test or package.
	Failed []string
	// NoTests names each package that ran zero tests: a pass with no
	// test run, or a package with no test files.
	NoTests []string
	// Unfinished names each package with events but no final
	// package-level pass, fail, or skip (output a test forged).
	Unfinished []string
	// Packages counts the packages the stream named.
	Packages int
	// Ran holds "package TestName" for every top-level test that has
	// a run event.
	Ran map[string]bool
	// Output holds the output of every failed test and package, and
	// every build message.
	Output string
}

// ReadGoTestJSON reads a go test -json stream. It fails closed on a
// line it cannot read and on a stream past the cap.
func ReadGoTestJSON(r io.Reader) (GoTestRun, error) {
	run := GoTestRun{Ran: map[string]bool{}}
	lr := &io.LimitedReader{R: r, N: maxGoTestJSON + 1}
	sc := bufio.NewScanner(lr)
	sc.Buffer(make([]byte, 0, 64*1024), maxGoTestLine)
	st := newGoTestState()
	n := 0
	for sc.Scan() {
		n++
		line := sc.Bytes()
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		var ev goTestEvent
		if err := json.Unmarshal(line, &ev); err != nil {
			return run, fmt.Errorf(
				"cannot read go test -json line %d", n)
		}
		st.add(&run, ev)
	}
	if err := sc.Err(); err != nil {
		return run, fmt.Errorf("cannot read go test -json: %v", err)
	}
	if lr.N == 0 {
		return run, fmt.Errorf("go test -json output is too large")
	}
	run.Output = st.out.String()
	run.Unfinished = st.unfinished()
	run.Packages = len(st.order)
	return run, nil
}

// goTestState follows the packages of one stream.
type goTestState struct {
	outputs map[string]*strings.Builder
	ran     map[string]int
	done    map[string]bool
	order   []string
	out     strings.Builder
}

func newGoTestState() *goTestState {
	return &goTestState{outputs: map[string]*strings.Builder{},
		ran: map[string]int{}, done: map[string]bool{}}
}

// add records one event and the package bookkeeping around it.
func (s *goTestState) add(run *GoTestRun, ev goTestEvent) {
	buildOnly := ev.Package == "" && ev.Action == "build-output"
	ev.Package = goEventPackage(ev)
	p := ev.Package
	if _, seen := s.done[p]; !seen && p != "" && !buildOnly {
		s.done[p] = false
		s.order = append(s.order, p)
	}
	if ev.Action == "run" && ev.Test != "" {
		s.ran[p]++
		if !strings.Contains(ev.Test, "/") {
			run.Ran[p+" "+ev.Test] = true
		}
	}
	if ev.Action == "build-fail" {
		s.done[p] = true
	}
	if ev.Test == "" && (ev.Action == "pass" || ev.Action == "fail" ||
		ev.Action == "skip") {
		s.done[p] = true
		if ev.Action != "fail" && s.ran[p] == 0 {
			run.NoTests = append(run.NoTests, p)
		}
	}
	addGoTestEvent(run, ev, s.outputs, &s.out)
}

// unfinished lists, in stream order, each package that never got its
// own final result.
func (s *goTestState) unfinished() []string {
	var left []string
	for _, p := range s.order {
		if !s.done[p] {
			left = append(left, p)
		}
	}
	return left
}

// goEventPackage names the package of an event. Build events carry
// only ImportPath, as "p [p.test]" or, for an external test package,
// "p_test [p.test]"; the package under test is the bracket part
// without ".test".
func goEventPackage(ev goTestEvent) string {
	if ev.Package != "" {
		return ev.Package
	}
	p := ev.ImportPath
	if i := strings.Index(p, " ["); i >= 0 {
		in := strings.TrimSuffix(p[i+2:], "]")
		if strings.HasSuffix(in, ".test") {
			return strings.TrimSuffix(in, ".test")
		}
		p = p[:i]
	}
	return p
}

// addGoTestEvent records one event.
func addGoTestEvent(run *GoTestRun, ev goTestEvent,
	outputs map[string]*strings.Builder, out *strings.Builder) {
	key := ev.Package + " " + ev.Test
	name := strings.TrimSpace(key)
	switch ev.Action {
	case "output":
		b := outputs[key]
		if b == nil {
			b = &strings.Builder{}
			outputs[key] = b
		}
		b.WriteString(ev.Output)
	case "build-output":
		out.WriteString(ev.Output)
	case "skip":
		if ev.Test != "" {
			run.Skipped = append(run.Skipped, name)
		}
	case "fail", "build-fail":
		run.Failed = append(run.Failed, name)
		if b := outputs[key]; b != nil {
			out.WriteString(b.String())
		}
	}
}

// GoTestVerdict turns a run into gate findings: one per skipped test
// and one per failure.
func GoTestVerdict(run GoTestRun, r *Report) {
	for _, s := range run.Skipped {
		r.Fail(s, 0, "a Go test was skipped in the official run",
			"make the test run and pass instead of skipping it")
	}
	if run.Packages == 0 {
		r.Fail("go test", 0, "the official run reported no Go package",
			"check that go test ran and wrote its -json output")
	}
	for _, p := range run.Unfinished {
		r.Fail(p, 0, "package "+p+" has no final result in the "+
			"official run",
			"do not print go test result lines from a test; let "+
				"go test report the package")
	}
	for _, p := range run.NoTests {
		r.Fail(p, 0, "package "+p+" ran no tests in the official run",
			"every Go package needs at least one Test function that "+
				"runs; make TestMain call m.Run()")
	}
	for _, f := range run.Failed {
		r.Fail(f, 0, "a Go test or package failed in the official run",
			"read the test output above and fix it")
	}
}
