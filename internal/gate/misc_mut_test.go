// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// mutation: isBannedCachePath
func TestMiscMutBannedCacheSegmentCounts(t *testing.T) {
	t.Parallel()
	// One segment named like a top output is a plain file, not a
	// folder of build output.
	for _, p := range []string{"target", "dist", "cache"} {
		if isBannedCachePath(p) {
			t.Errorf("%q alone must not be banned", p)
		}
	}
	if !isBannedCachePath("target/x") {
		t.Error("target/x must be banned")
	}
	// Two segments are the folder name itself, not a file inside it.
	for _, p := range []string{"engine_rust/target", "ui/dist"} {
		if isBannedCachePath(p) {
			t.Errorf("%q must not be banned", p)
		}
	}
	for _, p := range []string{"engine_rust/target/a", "ui/dist/a"} {
		if !isBannedCachePath(p) {
			t.Errorf("%q must be banned", p)
		}
	}
}

// mutation: ghRead
func TestMiscMutGhReadNoArgsFails(t *testing.T) {
	binDir := t.TempDir()
	root := t.TempDir()
	name, body := "gh", "#!/bin/sh\nexit 1\n"
	if runtime.GOOS == "windows" {
		name, body = "gh.bat", "@exit /b 1\r\n"
	}
	if err := os.WriteFile(filepath.Join(binDir, name),
		[]byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir)
	old := ghCommand
	ghCommand = "gh"
	t.Cleanup(func() { ghCommand = old })
	out, err := ghRead(context.Background(), root)
	if err == nil || out != nil {
		t.Fatalf("a failing gh with no args must fail, got %q %v",
			out, err)
	}
	if !strings.Contains(err.Error(), "gh") {
		t.Fatalf("the error must name gh: %v", err)
	}
}

// mutation: goFileDir
func TestMiscMutGoFileDirRootSlash(t *testing.T) {
	t.Parallel()
	if got := goFileDir("/a.go"); got != "./" {
		t.Fatalf("goFileDir(/a.go) = %q, want ./", got)
	}
	if got := goFileDir("a.go"); got != "." {
		t.Fatalf("goFileDir(a.go) = %q, want .", got)
	}
	if got := goFileDir("x/a.go"); got != "./x" {
		t.Fatalf("goFileDir(x/a.go) = %q, want ./x", got)
	}
}

// E-107: mutation: previousMisraWhy at exactly maxNeedPaths paths.
func TestMiscMutPreviousMisraAtCap(t *testing.T) {
	t.Parallel()
	changed := make([]string, maxNeedPaths)
	for i := range changed {
		changed[i] = fmt.Sprintf("docs/n%d.md", i)
	}
	idx := &Index{Changed: changed, Modes: map[string]string{}}
	if why := previousMisraWhy(idx); why != "" {
		t.Fatalf("%d plain paths need no MISRA: %q", maxNeedPaths, why)
	}
	idx.Changed = append(changed, "docs/extra.md")
	if why := previousMisraWhy(idx); !strings.Contains(why, "above") {
		t.Fatalf("%d paths must need MISRA: %q", maxNeedPaths+1, why)
	}
}

// mutation: pathTokens
func TestMiscMutPathTokensEdges(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"a":      "a",
		"z":      "z",
		"0":      "0",
		"9":      "9",
		"a-z/09": "a|z|09",
		"`{/:":   "",
	}
	for in, want := range cases {
		got := strings.Join(pathTokens(in), "|")
		if got != want {
			t.Errorf("pathTokens(%q) = %q, want %q", in, got, want)
		}
	}
}

// mutation: workflowOK
func TestMiscMutWorkflowBlockSecretBeforeDedent(t *testing.T) {
	t.Parallel()
	sha := strings.Repeat("a", 40)
	head := "name: x\non: push\npermissions:\n  contents: read\n" +
		"jobs:\n  x:\n    runs-on: ubuntu-24.04\n    steps:\n" +
		"      - name: s\n        run: |\n"
	tail := "      - uses: a@" + sha + "\n"
	clean := head + "          echo hi\n" + tail
	if !workflowOK(clean) {
		t.Fatal("a clean block scalar must pass")
	}
	bad := head + "          echo ${{ secrets.TOKEN }}\n" + tail
	if workflowOK(bad) {
		t.Fatal("a secret in a closed block scalar must fail")
	}
	// With no newline after the last line, only the dedent check sees
	// the secret: no empty line follows to catch it later.
	if workflowOK(strings.TrimSuffix(bad, "\n")) {
		t.Fatal("a secret closed by the last line must fail")
	}
}
