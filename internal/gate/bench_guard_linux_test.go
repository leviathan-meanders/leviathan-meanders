// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestBenchGuard(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, "base.txt")
	repeat := func(s string) string {
		return strings.Repeat(s, 5)
	}
	run := func(baseBody, newBody string) error {
		if err := os.WriteFile(base, []byte(baseBody), 0o600); err != nil {
			t.Fatal(err)
		}
		newFile := filepath.Join(dir, "new.txt")
		if err := os.WriteFile(newFile, []byte(newBody), 0o600); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(gitBash(t),
			filepath.Join("..", "..", "scripts", "bench-guard.sh"),
			base, newFile, "10")
		return cmd.Run()
	}
	line := "BenchmarkDenyMatcher200x50MB-8 1000 ns/op 0 allocs/op\n"
	if err := run(repeat(line), repeat(line)); err != nil {
		t.Fatalf("0/0 must pass: %v", err)
	}
	zero := "BenchmarkDenyMatcher200x50MB-8 1000 ns/op 0 allocs/op\n"
	one := "BenchmarkDenyMatcher200x50MB-8 1000 ns/op 1 allocs/op\n"
	if err := run(repeat(zero), repeat(one)); err == nil {
		t.Fatal("0/1 allocs must fail")
	}
	slow := "BenchmarkDenyMatcher200x50MB-8 1200 ns/op " +
		"0 allocs/op\n"
	if err := run(repeat(line), repeat(slow)); err == nil {
		t.Fatal("a 20% regression must fail")
	}
}
