// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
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

// mutationStep is the heavy workflow's one mutation step, byte for
// byte, up to the start of the step after it. It names no Gremlins: it
// runs heavyMutate, which heavyMutateSHA256 pins. A change to the step
// must change this text in the same commit.
const mutationStep = `      - name: Mutation tests
        timeout-minutes: 75
        env:
          MUT: ${{ needs.scope.outputs.mutate }}
          SHARD: ${{ matrix.shard }}
        run: '"$BASH" scripts/heavy-mutate.sh "$SHARD" 4'
      - name: `

// heavyMutate is the one script that runs Gremlins, from the root.
const heavyMutate = "scripts/heavy-mutate.sh"

// heavyMutateSHA256 pins heavyMutate byte for byte (LF endings, as
// committed), so a hard-coded worker count cannot slip in unseen.
const heavyMutateSHA256 = "9e9518f223bf83ebca458bd152f481a4" +
	"97ac1818e41c39be24f3b9ec00da48df"

// gremlinsReportLines are the only other workflow lines that may name
// Gremlins: the upload of its reports. scripts/heavy-report.sh reads
// them without naming the tool.
var gremlinsReportLines = []string{
	".cache/gremlins-*.json",
}

// gremlinsProblem names what is wrong with the lines of one workflow
// or script that name Gremlins or start heavyMutate, or "" when they
// are exactly the pinned ones. Only the heavy workflow may hold the
// mutation step.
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
		low := strings.ToLower(line)
		if strings.Contains(low, "gremlins") ||
			strings.Contains(low, "heavy-mutate") {
			got = append(got, strings.TrimSpace(line))
		}
	}
	if !slices.Equal(got, want) {
		return fmt.Sprintf("unpinned Gremlins lines: %q", got)
	}
	return ""
}

// heavyMutatePinProblem names a change to heavyMutate, or "" when its
// bytes match the pin.
func heavyMutatePinProblem(data []byte) string {
	sum := sha256.Sum256(data)
	got := hex.EncodeToString(sum[:])
	if got == heavyMutateSHA256 {
		return ""
	}
	return fmt.Sprintf("%s changed (SHA-256 %s): review the change, "+
		"then update heavyMutateSHA256", heavyMutate, got)
}

// readRepoFile reads one file by its slash path from the root.
func readRepoFile(t *testing.T, rel string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..",
		filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	return data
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

// TC-124, E-68: every workflow line that names Gremlins is pinned, and
// the pinned step itself names no Gremlins.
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
	if strings.Contains(strings.ToLower(mutationStep), "gremlins") {
		t.Error("the pinned step names Gremlins; only " + heavyMutate +
			" may run it")
	}
}

// TC-124, E-68: heavyMutate is pinned byte for byte, takes its size
// from cpu-plan.sh, and exports GOMAXPROCS.
func TestGremlinsScriptPinned(t *testing.T) {
	t.Parallel()
	data := readRepoFile(t, heavyMutate)
	if msg := heavyMutatePinProblem(data); msg != "" {
		t.Fatal(msg)
	}
	for _, want := range []string{
		`jobs=$("$BASH" scripts/cpu-plan.sh "$per")`,
		`export GOMAXPROCS="$per"`, `--workers "$jobs"`,
		`--map-workers "$jobs"`, `--test-cpu "$per"`,
	} {
		if !strings.Contains(string(data), want) {
			t.Errorf("%s lost %s", heavyMutate, want)
		}
	}
}

// TC-124, E-68: no script under scripts/ but heavyMutate names
// Gremlins or starts heavyMutate.
func TestGremlinsScriptsScan(t *testing.T) {
	t.Parallel()
	root := filepath.Join("..", "..")
	saw := false
	err := filepath.WalkDir(filepath.Join(root, "scripts"),
		func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || filepath.Ext(path) != ".sh" {
				return err
			}
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			if filepath.ToSlash(rel) == heavyMutate {
				saw = true
				return nil
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			if msg := gremlinsProblem(false, string(data)); msg != "" {
				t.Errorf("%s: %s", rel, msg)
			}
			return nil
		})
	if err != nil {
		t.Fatal(err)
	}
	if !saw {
		t.Fatalf("%s is missing", heavyMutate)
	}
}

// TC-124: any change to heavyMutate, however small, breaks the pin.
func TestGremlinsScriptPinCases(t *testing.T) {
	t.Parallel()
	good := string(readRepoFile(t, heavyMutate))
	if msg := heavyMutatePinProblem([]byte(good)); msg != "" {
		t.Fatal(msg)
	}
	for i, bad := range []string{
		strings.Replace(good, `--workers "$jobs"`, "--workers 64", 1),
		strings.Replace(good, "per=2", "per=2\njobs=64", 1),
		strings.ReplaceAll(good, "\n", "\r\n"),
		good + "\n", good[:len(good)-1], "",
	} {
		msg := heavyMutatePinProblem([]byte(bad))
		if !strings.HasPrefix(msg, heavyMutate+" changed") ||
			!strings.Contains(msg, "update heavyMutateSHA256") {
			t.Errorf("case %d: got %q, want a pin failure", i, msg)
		}
	}
}

// TC-124: each way to oversize or add a Gremlins run is refused.
func TestGremlinsProblemCases(t *testing.T) {
	t.Parallel()
	good := "jobs:\n  mutation:\n    steps:\n" + mutationStep +
		"Upload reports\n          path: |\n            " +
		strings.Join(gremlinsReportLines, "\n            ") + "\n"
	swap := func(old, with string) string {
		if !strings.Contains(good, old) {
			t.Fatalf("the sample lacks %q", old)
		}
		return strings.Replace(good, old, with, 1)
	}
	step := "the Mutation tests step is not the pinned text"
	lines := "unpinned Gremlins lines: "
	again := "      - name: Again\n        run: " +
		`'"$BASH" scripts/heavy-mutate.sh 1 1'` + "\n"
	cases := []struct {
		heavy bool
		src   string
		want  string
	}{
		{true, good, ""},
		{false, "jobs:\n  test:\n    steps: []\n", ""},
		{false, "#!/usr/bin/env bash\necho fine\n", ""},
		{true, "jobs:\n", step},
		{true, swap(`"$SHARD" 4'`, `"$SHARD" 4 --workers=64'`), step},
		{true, swap(`"$SHARD" 4'`, `"$SHARD" 1'`), step},
		{true, swap("timeout-minutes: 75\n", ""), step},
		{true, swap("          SHARD:", "          GOMAXPROCS: 64\n"+
			"          SHARD:"), step},
		{true, good + mutationStep + "Again\n", step},
		{true, good + again, lines},
		{true, good + "        run: gremlins unleash --workers=64\n",
			lines},
		{true, good + "# GREMLINS unleash --workers=64\n", lines},
		{true, swap(".cache/gremlins-*.json\n", ""), lines},
		{false, "run: gremlins  run ./x --workers=64\n", lines},
		{false, good, lines},
		{false, again, lines},
		{false, "#!/usr/bin/env bash\n\"$RUNNER_TEMP/bin/gremlins\" " +
			"unleash ./... --workers 64\n", lines},
		{false, "#!/usr/bin/env bash\n\"$BASH\" scripts/heavy-mutate.sh" +
			" 1 1\n", lines},
	}
	for i, c := range cases {
		got := gremlinsProblem(c.heavy, c.src)
		if (c.want == "") != (got == "") || !strings.HasPrefix(got, c.want) {
			t.Errorf("case %d: got %q, want %q", i, got, c.want)
		}
	}
}
