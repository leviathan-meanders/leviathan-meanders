// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

const fakeReproGo = `#!/usr/bin/env bash
set -eu
printf 'CACHE:%s ARGS:%s\n' "${GOCACHE:-}" "$*" >> "$CALLS"
case "${GOCACHE:-}" in
  /*|[A-Za-z]:/*|[A-Za-z]:\\*) ;;
  *)
    echo "GOCACHE is not an absolute path" >&2
    exit 2
    ;;
esac
[ -n "${REPRO_FAIL:-}" ] && exit 1
out=""
while [ "$#" -gt 0 ]; do
  case "$1" in
    -o) out="$2"; shift 2 ;;
    *) shift ;;
  esac
done
[ -n "$out" ] || exit 9
if [ -n "${REPRO_DIFF:-}" ]; then
  if mkdir "$CALLS.once" 2>/dev/null; then
    printf 'build-one\n' > "$out"
  else
    printf 'build-two\n' > "$out"
  fi
else
  printf 'same-binary\n' > "$out"
fi
`

func runReproScript(t *testing.T, env ...string) (string, string, int) {
	t.Helper()
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	if err := os.MkdirAll(bin, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "go"), []byte(fakeReproGo),
		0o700); err != nil {
		t.Fatal(err)
	}
	script, err := filepath.Abs(filepath.Join("..", "..", "scripts",
		"heavy-repro.sh"))
	if err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(dir, "calls.txt")
	base := slices.DeleteFunc(heavyFreeEnv(), func(kv string) bool {
		k, _, _ := strings.Cut(kv, "=")
		return strings.HasPrefix(k, "REPRO_")
	})
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, gitBash(t), script)
	cmd.Dir = dir
	cmd.Env = append(base, append([]string{"CALLS=" + log,
		"PATH=" + bin + string(os.PathListSeparator) + os.Getenv("PATH")},
		env...)...)
	cmd.WaitDelay = waitDelay
	out, err := cmd.CombinedOutput()
	code := 0
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		code = exit.ExitCode()
	} else if err != nil {
		t.Fatalf("heavy-repro.sh: %v", err)
	}
	calls, _ := os.ReadFile(log)
	return string(calls), string(out), code
}

func checkReproHappy(t *testing.T) {
	t.Helper()
	calls, out, code := runReproScript(t, "GITHUB_ACTIONS=true",
		"MODE=full")
	if code != 0 || !strings.Contains(out, "repro build 1:") ||
		!strings.Contains(out, "repro build 2:") {
		t.Fatalf("happy path: exit %d\n%s\n%s", code, calls, out)
	}
	lines := strings.Split(strings.TrimSpace(calls), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 go calls, got %d:\n%s", len(lines), calls)
	}
	var caches [2]string
	for i, line := range lines {
		cachePart, argsPart, ok := strings.Cut(line, " ARGS:")
		if !ok || !strings.HasPrefix(cachePart, "CACHE:") {
			t.Fatalf("bad call line %q", line)
		}
		caches[i] = strings.TrimPrefix(cachePart, "CACHE:")
		isAbs := strings.HasPrefix(caches[i], "/") ||
			filepath.IsAbs(caches[i])
		if !isAbs || !strings.Contains(caches[i],
			".cache/repro-c") {
			t.Fatalf("unexpected GOCACHE %q", caches[i])
		}
		for _, flag := range []string{"build", "-a", "-trimpath",
			"-buildvcs=false", "-o", "./cmd/lm-gate"} {
			if !strings.Contains(" "+argsPart+" ", " "+flag+" ") {
				t.Fatalf("missing %q in %q", flag, argsPart)
			}
		}
	}
	if caches[0] == caches[1] {
		t.Fatalf("expected distinct GOCACHE dirs, both %q", caches[0])
	}
}

// TestReproScript verifies heavy-repro.sh refuses outside GitHub
// Actions and non-full modes, uses isolated GOCACHE builds, and catches
// digest mismatches and go build failures.
func TestReproScript(t *testing.T) {
	t.Parallel()
	for _, e := range [][]string{
		{"GITHUB_ACTIONS=", "MODE=full"},
		{"GITHUB_ACTIONS=true", "MODE=scoped"},
	} {
		if c, _, k := runReproScript(t, e...); k != 2 || c != "" {
			t.Fatalf("repro %v: exit %d %q", e, k, c)
		}
	}
	checkReproHappy(t)
	if _, out, k := runReproScript(t, "GITHUB_ACTIONS=true", "MODE=full",
		"REPRO_DIFF=1"); k != 1 || !strings.Contains(out,
		"reproducible build mismatch") {
		t.Fatalf("mismatch path: exit %d\n%s", k, out)
	}
	if _, out, k := runReproScript(t, "GITHUB_ACTIONS=true", "MODE=full",
		"REPRO_FAIL=1"); k == 0 {
		t.Fatalf("failing go build must fail: exit %d\n%s", k, out)
	}
}
