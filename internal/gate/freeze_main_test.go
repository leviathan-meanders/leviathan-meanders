// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

// TestMain lets the test binary stand in for gh, so the freeze check
// runs its real command path without a network or a GitHub account.
func TestMain(m *testing.M) {
	if os.Getenv("LM_FAKE_GH") == "1" {
		os.Exit(fakeGH())
	}
	if os.Getenv("LM_CHECK_REL_TOOL") == "1" {
		err := CheckToolPaths(os.Getenv("LM_CHECK_ROOT"))
		if err != nil && strings.Contains(err.Error(), "relative") {
			os.Exit(0)
		}
		fmt.Fprintf(os.Stderr, "got %v\n", err)
		os.Exit(1)
	}
	code := m.Run()
	cleanupTemplates()
	os.Exit(code)
}

func fakeGHToken() int {
	if os.Getenv("LM_FAKE_TOKEN_ERR") == "1" {
		fmt.Fprintln(os.Stderr, "not logged in")
		return 1
	}
	tok := os.Getenv("LM_FAKE_TOKEN")
	if tok == "" && os.Getenv("LM_FAKE_TOKEN_EMPTY") != "1" {
		tok = "test-tok"
	}
	fmt.Println(tok)
	return 0
}

func fakeGHCheck(args string) int {
	if os.Getenv("LM_FAKE_CHECK_ENV") == "1" {
		if os.Getenv("GH_REPO") != "" ||
			os.Getenv("GH_HOST") != "github.com" {
			fmt.Fprintln(os.Stderr, "a repo override reached gh")
			return 4
		}
		if !strings.Contains(args, "--repo o/r") {
			fmt.Fprintln(os.Stderr, "gh was not pinned to the origin")
			return 3
		}
	}
	if os.Getenv("LM_FAKE_CHECK_ARGS") == "1" {
		want, jsonWant := "", ""
		switch {
		case strings.HasPrefix(args, "run list"):
			want = "--workflow heavy.yml --branch main --limit 50"
			jsonWant = "--json databaseId,headSha,status," +
				"conclusion,createdAt,event"
		case strings.HasPrefix(args, "issue list"):
			want = "--state open --label ci-failure --limit 100"
			jsonWant = "--json number,title,state,labels"
		}
		if want == "" || !strings.Contains(args, want) ||
			!strings.Contains(args, jsonWant) ||
			!strings.Contains(args, "--repo o/r") {
			fmt.Fprintln(os.Stderr, "gh filter or repo is wrong")
			return 5
		}
	}
	return 0
}

func fakeGH() int {
	args := strings.Join(os.Args[1:], " ")
	if code := fakeGHCheck(args); code != 0 {
		return code
	}
	if strings.HasPrefix(args, "auth token") {
		return fakeGHToken()
	}
	if os.Getenv("LM_FAKE_STDERR") != "" {
		fmt.Fprint(os.Stderr, os.Getenv("LM_FAKE_STDERR"))
		return 1
	}
	if os.Getenv("LM_FAKE_ISSUE_ERR") == "1" &&
		strings.HasPrefix(args, "issue list") {
		fmt.Fprintln(os.Stderr, "issue read failed")
		return 1
	}
	if os.Getenv("LM_FAKE_RUN_ERR") == "1" &&
		strings.HasPrefix(args, "run list") {
		fmt.Fprintln(os.Stderr, "run read failed")
		return 1
	}
	switch {
	case strings.HasPrefix(args, "run list"):
		fmt.Print(os.Getenv("LM_FAKE_RUNS"))
	case strings.HasPrefix(args, "issue list"):
		fmt.Print(os.Getenv("LM_FAKE_ISSUES"))
	default:
		fmt.Fprintln(os.Stderr, "unexpected gh command")
		return 2
	}
	if n, err := strconv.Atoi(os.Getenv("LM_FAKE_DELAY")); err == nil && n > 0 {
		// A stand-in for a hung gh: it stays busy until the delay ends.
		end := time.Now().Add(time.Duration(n) * time.Second)
		for time.Now().Before(end) {
			time.Sleep(100 * time.Millisecond)
		}
	}
	fakePad()
	return 0
}

// fakePad writes LM_FAKE_PAD spaces, for the output-cap tests.
func fakePad() {
	n, err := strconv.Atoi(os.Getenv("LM_FAKE_PAD"))
	if err != nil || n <= 0 {
		return
	}
	chunk := strings.Repeat(" ", 64*1024)
	for n > 0 {
		k := n
		if k > len(chunk) {
			k = len(chunk)
		}
		fmt.Print(chunk[:k])
		n -= k
	}
}

func TestIsTestPathSkipsDocs(t *testing.T) {
	for _, p := range []string{"docs/tests/guide.md", "docs/a_test.go",
		"tests/guide.md"} {
		if isTestPath(p) {
			t.Fatalf("%s must not count as a test", p)
		}
	}
	if !isTestPath("internal/tests/x.go") {
		t.Fatal("a code path under tests is a test")
	}
}

func makeDirLink(t *testing.T, link, target string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		out, err := exec.Command("cmd", "/c", "mklink", "/J", link,
			target).CombinedOutput()
		if err != nil {
			t.Fatalf("mklink %s -> %s: %v: %s", link, target, err, out)
		}
		return
	}
	if err := os.Symlink(target, link); err != nil {
		t.Fatalf("symlink %s -> %s: %v", link, target, err)
	}
}

func TestInsideToolHopLimit(t *testing.T) {
	base := t.TempDir()
	work := filepath.Join(base, "work")
	outside := filepath.Join(base, "outside")
	for _, d := range []string{work, outside} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if insideTool(work, base) {
		t.Fatal("parent directory must not count as inside worktree")
	}
	if !insideTool(filepath.Join(base, "missing"),
		filepath.Join(base, "missing", "git")) {
		t.Fatal("missing root containment must still return true")
	}
	curOut, curIn := outside, work
	for i := 1; i <= 16; i++ {
		nextOut := filepath.Join(base, fmt.Sprintf("o%d", i))
		nextIn := filepath.Join(base, fmt.Sprintf("i%d", i))
		makeDirLink(t, nextOut, curOut)
		makeDirLink(t, nextIn, curIn)
		curOut, curIn = nextOut, nextIn
	}
	if insideTool(work, filepath.Join(curOut, "sub", "git")) {
		t.Fatal("16-hop link outside worktree must be allowed")
	}
	if !insideTool(work, filepath.Join(curIn, "sub", "git")) {
		t.Fatal("16-hop link into worktree must be refused")
	}
	hop17 := filepath.Join(base, "o17")
	makeDirLink(t, hop17, curOut)
	if !insideTool(work, filepath.Join(hop17, "git")) {
		t.Fatal("17-hop tool path must fail closed")
	}
	if !insideTool(hop17, filepath.Join(outside, "git")) {
		t.Fatal("17-hop root path must fail closed")
	}
	vParent := filepath.Join(base, "vp")
	vWork := filepath.Join(vParent, "work")
	if err := os.MkdirAll(vWork, 0o755); err != nil {
		t.Fatal(err)
	}
	makeDirLink(t, filepath.Join(vParent, "leviathan-meanders-vault"),
		hop17)
	if !insideTool(vWork, filepath.Join(outside, "git")) {
		t.Fatal("17-hop vault path must fail closed")
	}
}

func TestResolvePathChainedDotDotAndDevicePrefix(t *testing.T) {
	base := t.TempDir()
	repo := filepath.Join(base, "repo")
	repoSub := filepath.Join(repo, "sub")
	repoBin := filepath.Join(repo, "bin")
	outSub := filepath.Join(base, "out", "sub")
	for _, d := range []string{repoSub, repoBin, outSub} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	link1 := filepath.Join(outSub, "link1")
	makeDirLink(t, link1, repoSub)
	sep := string(filepath.Separator)
	wantBin, err := resolvePath(filepath.Join(repoBin, "git"))
	if err != nil {
		t.Fatal(err)
	}
	withDot := outSub + sep + "." + sep + "link1" + sep + ".." + sep +
		"bin" + sep + "git"
	if got, err := resolvePath(withDot); err != nil || got != wantBin {
		t.Fatalf("resolvePath(%q) = %q %v, want %q", withDot, got, err,
			wantBin)
	}
	escaped := link1 + sep + ".." + sep + ".." + sep + "out" + sep + "git"
	if insideTool(repo, escaped) {
		t.Fatal("chained .. exiting repo must not be inside repo")
	}
	if runtime.GOOS != "windows" {
		if err := os.Symlink("../bin",
			filepath.Join(repoSub, "b")); err != nil {
			t.Fatal(err)
		}
		if !insideTool(repo, filepath.Join(link1, "b", "git")) {
			t.Fatal("chained relative symlink into repo must be refused")
		}
	}
}

func TestStripDevicePrefix(t *testing.T) {
	cases := []struct {
		in, want string
		ok       bool
	}{
		{"abc", "abc", true},
		{`\\?\`, "", false},
		{`\??\`, "", false},
		{`\\?\A:\`, `A:\`, true},
		{`\\?\Z:\`, `Z:\`, true},
		{`\\.\a:\`, `a:\`, true},
		{`\\.\z:\`, `z:\`, true},
		{`//?/C:/repo/bin/git.exe`, `C:/repo/bin/git.exe`, true},
		{`\??\C:\repo\bin\git.exe`, `C:\repo\bin\git.exe`, true},
		{`/??/C:/repo/bin/git.exe`, `C:/repo/bin/git.exe`, true},
		{`\\?\@:\x`, "", false},
		{`\\?\[:\x`, "", false},
		{"\\\\?\\`:\\x", "", false},
		{`\\?\{:\x`, "", false},
		{`\\?\C:`, "", false},
		{`\\?\C:x`, "", false},
		{`\??\Volume{1}\repo\bin`, "", false},
		{`\\?\UNC\srv\share\git.exe`, "", false},
		{`\\.\PhysicalDrive0`, "", false},
		{`/usr/bin/git`, `/usr/bin/git`, true},
	}
	for _, c := range cases {
		got, err := stripDevicePrefix(c.in)
		if (err == nil) != c.ok || got != c.want {
			t.Errorf("%q: got %q %v want %q %v",
				c.in, got, err, c.want, c.ok)
		}
	}
}

func TestAnchorPathAndWinRoots(t *testing.T) {
	cases := []struct {
		p, cur, sep   string
		win, anchored bool
		wantCur, rest string
		ok            bool
	}{
		{`C:\repo\bin`, `D:\out`, `\`, true, true, `C:\`, `repo\bin`, true},
		{`a:/x`, `D:\out`, `\`, true, true, `a:\`, `x`, true},
		{`C:`, `D:\out`, `\`, true, false, "", "", false},
		{`C:repo`, `D:\out`, `\`, true, false, "", "", false},
		{`C`, `D:\out`, `\`, true, false, `D:\out`, `C`, true},
		{`\repo\bin`, `D:\out`, `\`, true, true, `D:\`, `repo\bin`, true},
		{`/repo/bin`, `D:\out`, `\`, true, true, `D:\`, `repo/bin`, true},
		{`\`, `D:\out`, `\`, true, true, `D:\`, "", true},
		{`\\`, `D:\out`, `\`, true, false, "", "", false},
		{`//srv/share/git`, `D:\out`, `\`, true, false, "", "", false},
		{`\repo\bin`, `/nodrive`, `\`, true, false, "", "", false},
		{`..\bin`, `D:\out`, `\`, true, false, `D:\out`, `..\bin`, true},
		{"", `D:\out`, `\`, true, false, `D:\out`, "", true},
		{`/repo/bin`, `/out`, `/`, false, true, `/`, `repo/bin`, true},
		{`../bin`, `/out`, `/`, false, false, `/out`, `../bin`, true},
		{"", `/out`, `/`, false, false, `/out`, "", true},
	}
	for _, c := range cases {
		cur, rest, anc, err := anchorPath(c.p, c.cur, c.sep, c.win)
		if (err == nil) != c.ok || cur != c.wantCur || rest != c.rest ||
			anc != c.anchored {
			t.Errorf("anchorPath(%q,%q,%v)=%q,%q,%v,%v",
				c.p, c.cur, c.win, cur, rest, anc, err)
		}
	}
	if len(splitPathParts(`a\b/c`, true)) != 3 ||
		len(splitPathParts(`a\b/c`, false)) != 2 {
		t.Fatal("splitPathParts win flag mismatch")
	}
	if runtime.GOOS == "windows" {
		base := t.TempDir()
		repo := filepath.Join(base, "repo")
		bin := filepath.Join(repo, "bin")
		if err := os.MkdirAll(bin, 0o755); err != nil {
			t.Fatal(err)
		}
		t.Chdir(base)
		vol := filepath.VolumeName(repo)
		rooted := repo[len(vol):]
		gitExe := filepath.Join(bin, "git.exe")
		if !insideTool(rooted, gitExe) ||
			!insideTool(filepath.ToSlash(rooted), gitExe) {
			t.Fatalf("Windows drive-rooted path missed: %s", rooted)
		}
		for _, bad := range []string{`C:repo`, `\\srv\share\git.exe`,
			`\\?\` + gitExe, `\??\` + gitExe} {
			if !insideTool(repo, bad) {
				t.Fatalf("Windows special path must fail closed: %s", bad)
			}
		}
	}
}

func TestCheckEnclosingTools(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "repo")
	bin := filepath.Join(root, "bin")
	deep := filepath.Join(root, "sub", "deep")
	noGit := filepath.Join(base, "nogit")
	noGitBin := filepath.Join(noGit, "bin")
	for _, d := range []string{bin, deep, noGitBin,
		filepath.Join(root, ".git")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := CheckEnclosingTools(deep); err != nil {
		t.Fatalf("clean PATH from subdir must pass: %v", err)
	}
	if err := CheckEnclosingTools(`\\?\UNC\srv\share`); err == nil {
		t.Fatal("unresolvable start path must fail closed")
	}
	symSub := filepath.Join(base, "sym-sub")
	makeDirLink(t, symSub, deep)
	ext := ""
	if runtime.GOOS == "windows" {
		ext = ".bat"
	}
	for _, p := range []string{
		filepath.Join(bin, "git"+ext),
		filepath.Join(noGitBin, "git"+ext),
	} {
		if err := os.WriteFile(p, []byte("@echo ok\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", noGitBin)
	if err := CheckEnclosingTools(noGit); err == nil {
		t.Fatal("planted git in non-git start dir must be refused")
	}
	t.Setenv("PATH", bin)
	if err := CheckEnclosingTools(deep); err == nil {
		t.Fatal("planted git in ancestor .git root must be refused")
	}
	if err := CheckEnclosingTools(symSub); err == nil {
		t.Fatal("planted git via linked subdir must be refused")
	}
}
