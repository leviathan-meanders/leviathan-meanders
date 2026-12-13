// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// runCPUPlan runs scripts/cpu-plan.sh with one argument and extra
// environment entries. It returns the trimmed output and exit code.
func runCPUPlan(t *testing.T, arg string, env ...string) (string, int) {
	t.Helper()
	// A hung script or stand-in nproc fails the test in one minute.
	// WaitDelay stops the wait for the pipes once bash is killed, so a
	// hung child of bash that still holds them cannot hold the test.
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, gitBash(t),
		filepath.Join("..", "..", "scripts", "cpu-plan.sh"), arg)
	cmd.Env = append(os.Environ(), env...)
	cmd.WaitDelay = waitDelay
	out, err := cmd.Output()
	if ctx.Err() != nil {
		t.Fatalf("cpu-plan.sh %q timed out: %v", arg, ctx.Err())
	}
	text := strings.TrimSpace(string(out))
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return text, exit.ExitCode()
	}
	if err != nil {
		t.Fatalf("cpu-plan.sh %q: %v", arg, err)
	}
	return text, 0
}

// TC-124, E-68: the job count is the core count divided by the threads
// each job uses, so jobs x threads never exceeds the cores. The count
// is the machine's own, whatever OMP_NUM_THREADS says.
func TestCPUPlanFitsTheCores(t *testing.T) {
	t.Parallel()
	text, code := runCPUPlan(t, "1")
	cores, err := strconv.Atoi(text)
	if code != 0 || err != nil || cores < 1 || cores > runtime.NumCPU() {
		t.Fatalf("one thread per job: got %q, exit %d, on %d CPUs",
			text, code, runtime.NumCPU())
	}
	wants := map[string]string{
		"1": strconv.Itoa(cores), strconv.Itoa(cores): "1",
	}
	if cores >= 2 {
		wants["2"] = strconv.Itoa(cores / 2)
	}
	for arg, want := range wants {
		if got, code := runCPUPlan(t, arg); got != want || code != 0 {
			t.Errorf("cpu-plan %s: got %q exit %d, want %q",
				arg, got, code, want)
		}
	}
	for _, env := range []string{
		"OMP_NUM_THREADS=4096", "OMP_THREAD_LIMIT=1",
	} {
		if got, code := runCPUPlan(t, "1", env); got != text || code != 0 {
			t.Errorf("%s changed the plan: got %q exit %d, want %q",
				env, got, code, text)
		}
	}
}

// TC-124, E-68: a thread count that cannot fit, is not a plain whole
// number, or is too long for Bash to compare is refused with exit 3
// and no output.
func TestCPUPlanRefusesBadValues(t *testing.T) {
	t.Parallel()
	text, _ := runCPUPlan(t, "1")
	cores, err := strconv.Atoi(text)
	if err != nil {
		t.Fatalf("no core count: %q", text)
	}
	refused := []string{"", "0", "08", "x", "-1", "2.5", " 2", "2 ",
		"10000", "9223372036854775808", "18446744073709551617",
		"99999999999999999999", strconv.Itoa(cores + 1)}
	for _, arg := range refused {
		if got, code := runCPUPlan(t, arg); code != 3 || got != "" {
			t.Errorf("cpu-plan %q: got %q exit %d, want refused",
				arg, got, code)
		}
	}
}

// TC-124: a core count the script cannot trust is refused too. A
// stand-in nproc, first on the PATH, prints each bad count.
func TestCPUPlanRefusesBadCoreCount(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := "PATH=" + dir + string(os.PathListSeparator) +
		os.Getenv("PATH")
	fake := func(prints string) {
		body := "#!/usr/bin/env bash\necho '" + prints + "'\n"
		if prints == "FAIL" {
			body = "#!/usr/bin/env bash\nexit 7\n"
		}
		name := filepath.Join(dir, "nproc")
		if err := os.WriteFile(name, []byte(body), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	fake("8")
	if got, code := runCPUPlan(t, "2", path); got != "4" || code != 0 {
		t.Fatalf("the stand-in nproc was not used: %q exit %d", got, code)
	}
	for _, bad := range []string{"", "0", "x", "8 8", "-4", "10000",
		"99999999999999999999", "FAIL"} {
		fake(bad)
		if got, code := runCPUPlan(t, "2", path); code != 3 || got != "" {
			t.Errorf("core count %q: got %q exit %d, want refused",
				bad, got, code)
		}
	}
}

// mutationStep is the one Gremlins run the workflows may hold, byte
// for byte, up to the start of the step after it. A change to the step
// must change this text in the same commit, so a hard-coded worker
// count cannot slip in unseen.
const mutationStep = `      - name: Mutation tests
        timeout-minutes: 75
        env:
          MUT: ${{ needs.scope.outputs.mutate }}
        run: |
          set -euo pipefail
          export GOFLAGS=
          read -ra pk <<< "$MUT"
          if [ "${#pk[@]}" -eq 0 ]; then
            echo "No Go package to mutate in this scope."
            exit 0
          fi
          GOBIN="$RUNNER_TEMP/bin" go install \
            github.com/go-gremlins/gremlins/cmd/gremlins@v0.8.0
          # Never more test threads than cores (spec 00 E-68): jobs x
          # threads per job fits the runner, and GOMAXPROCS caps every
          # Go process the run starts.
          per=2
          jobs=$("$BASH" scripts/cpu-plan.sh "$per")
          export GOMAXPROCS="$per"
          i=0
          for p in "${pk[@]}"; do
            # Each report is named after its place and package folder.
            i=$((i + 1))
            n="${p#./}"
            n="${n//\//_}"
            if [ "$n" = . ]; then n=root; fi
            "$RUNNER_TEMP/bin/gremlins" unleash "$p" \
              --threshold-efficacy 95 --threshold-mcover 95 \
              --workers "$jobs" --test-cpu "$per" \
              --map-workers "$jobs" --test-selection \
              --timeout-min 30s --timeout-max 2m \
              --output ".cache/gremlins-$i-$n.json" \
              --fail-on=timed-out,errored
          done
      - name: `

// gremlinsReportLines are the only other workflow lines that may name
// Gremlins: the upload of its reports. scripts/heavy-report.sh reads
// them without naming the tool.
var gremlinsReportLines = []string{
	".cache/gremlins-*.json",
}

// gremlinsProblem names what is wrong with the lines of one workflow
// that name Gremlins, or "" when they are exactly the pinned ones.
// Only the heavy workflow may hold the mutation step.
func gremlinsProblem(heavy bool, src string) string {
	rest, want := src, []string(nil)
	if heavy {
		if strings.Count(src, mutationStep) != 1 {
			return "the Mutation tests step is not the pinned text"
		}
		rest = strings.Replace(src, mutationStep, "", 1)
		want = gremlinsReportLines
	}
	var got []string
	for _, line := range strings.Split(rest, "\n") {
		if strings.Contains(strings.ToLower(line), "gremlins") {
			got = append(got, strings.TrimSpace(line))
		}
	}
	if !slices.Equal(got, want) {
		return fmt.Sprintf("unpinned Gremlins lines: %q", got)
	}
	return ""
}

// workflowFiles lists every workflow, with either file ending.
func workflowFiles(t *testing.T) []string {
	t.Helper()
	var files []string
	for _, ext := range []string{"*.yml", "*.yaml"} {
		found, err := filepath.Glob(filepath.Join("..", "..", ".github",
			"workflows", ext))
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, found...)
	}
	return files
}

// TC-124, E-68: every workflow line that names Gremlins is pinned. The
// one run takes its size from cpu-plan.sh and exports GOMAXPROCS.
func TestWorkflowsPinGremlins(t *testing.T) {
	t.Parallel()
	sawHeavy := false
	for _, f := range workflowFiles(t) {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		heavy := filepath.Base(f) == "heavy.yml"
		sawHeavy = sawHeavy || heavy
		if msg := gremlinsProblem(heavy, string(data)); msg != "" {
			t.Errorf("%s: %s", f, msg)
		}
	}
	if !sawHeavy {
		t.Fatal("heavy.yml is missing")
	}
	for _, want := range []string{
		`jobs=$("$BASH" scripts/cpu-plan.sh "$per")`,
		`export GOMAXPROCS="$per"`, `--workers "$jobs"`,
		`--map-workers "$jobs"`, `--test-cpu "$per"`,
	} {
		if !strings.Contains(mutationStep, want) {
			t.Errorf("the pinned step lost %s", want)
		}
	}
}

// TC-124: each way to oversize or add a Gremlins run is refused.
func TestGremlinsProblemCases(t *testing.T) {
	t.Parallel()
	good := "jobs:\n  heavy:\n    steps:\n" + mutationStep +
		"Upload reports\n            " +
		strings.Join(gremlinsReportLines, "\n          ") + "\n"
	swap := func(old, with string) string {
		if !strings.Contains(good, old) {
			t.Fatalf("the sample lacks %q", old)
		}
		return strings.Replace(good, old, with, 1)
	}
	step := "the Mutation tests step is not the pinned text"
	cases := []struct {
		heavy bool
		src   string
		want  string
	}{
		{true, good, ""},
		{false, "jobs:\n  test:\n    steps: []\n", ""},
		{true, "jobs:\n", step},
		{true, swap(`--workers "$jobs"`, "--workers 4"), step},
		{true, swap(`--test-cpu "$per" `, ""), step},
		{true, swap("per=2", "per=2\n          jobs=64"), step},
		{true, swap(`unleash "$p"`, "unleash ./..."), step},
		{true, swap("errored\n", "errored \\\n            --workers=64\n"),
			step},
		{true, swap("errored\n", "errored\n          echo more\n"), step},
		{true, good + mutationStep + "Again\n", step},
		{true, good + "# GREMLINS unleash --workers=64\n",
			"unpinned Gremlins lines: "},
		{true, swap(".cache/gremlins-*.json\n", ""),
			"unpinned Gremlins lines: "},
		{false, "run: gremlins  run ./x --workers=64\n",
			"unpinned Gremlins lines: "},
		{false, good, "unpinned Gremlins lines: "},
	}
	for i, c := range cases {
		got := gremlinsProblem(c.heavy, c.src)
		if (c.want == "") != (got == "") || !strings.HasPrefix(got, c.want) {
			t.Errorf("case %d: got %q, want %q", i, got, c.want)
		}
	}
}
