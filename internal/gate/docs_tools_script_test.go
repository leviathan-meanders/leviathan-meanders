// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"
)

// newDocsToolsRepo creates a Git repo and unlocks .cache/tools on exit.
func newDocsToolsRepo(t *testing.T) string {
	t.Helper()
	repo := filepath.Join(t.TempDir(), "repo")
	if err := os.MkdirAll(repo, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		tools := filepath.Join(repo, ".cache", "tools")
		walk := func(p string, _ fs.DirEntry, err error) error {
			if err == nil {
				err = os.Chmod(p, 0o700)
			}
			if err != nil && !errors.Is(err, fs.ErrNotExist) {
				t.Error(err)
			}
			return nil
		}
		if err := filepath.WalkDir(tools, walk); err != nil &&
			!errors.Is(err, fs.ErrNotExist) {
			t.Error(err)
		}
	})
	gitOut(t, repo, "init", "-q")
	return repo
}

// runDocsToolsScript runs script in repo with stubs first on PATH.
func runDocsToolsScript(t *testing.T, script, repo string,
	stubs map[string]string, extraEnv ...string) (string, int) {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "bin")
	if err := os.MkdirAll(bin, 0o700); err != nil {
		t.Fatal(err)
	}
	for name, body := range stubs {
		p := filepath.Join(bin, name)
		if err := os.WriteFile(p, []byte("#!/bin/bash\n"+body),
			0o700); err != nil {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, gitBash(t), script)
	cmd.Dir = repo
	env := append(heavyFreeEnv(), "PATH="+bin+
		string(os.PathListSeparator)+os.Getenv("PATH"))
	cmd.Env = append(env, extraEnv...)
	cmd.WaitDelay = waitDelay
	out, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		t.Fatalf("docs-tools.sh: %v", err)
	}
	return string(out), cmd.ProcessState.ExitCode()
}

// runDocsTools runs scripts/docs-tools.sh in a new repo with stubs.
func runDocsTools(t *testing.T, s map[string]string) (string, string, int) {
	t.Helper()
	repo := newDocsToolsRepo(t)
	out, code := runDocsToolsScript(t, repoScript(t, "docs-tools.sh"),
		repo, s)
	return repo, out, code
}

// assertCacheEmpty fails if any .cache subfolder has leftover files.
func assertCacheEmpty(t *testing.T, repo string, subs ...string) {
	t.Helper()
	for _, sub := range subs {
		ents, err := os.ReadDir(filepath.Join(repo, ".cache", sub))
		if err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		for _, e := range ents {
			t.Errorf(".cache/%s keeps %s", sub, e.Name())
		}
	}
}

// writeTarGz writes a 1-file .tar.gz at dst and returns its SHA-256.
func writeTarGz(t *testing.T, dst, member string, body []byte) string {
	t.Helper()
	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gw)
	hdr := &tar.Header{
		Typeflag: tar.TypeReg,
		Name:     member,
		Mode:     0o755,
		Size:     int64(len(body)),
	}
	for _, fn := range []func() error{
		func() error { return tw.WriteHeader(hdr) },
		func() error { _, err := tw.Write(body); return err },
		tw.Close, gw.Close,
		func() error { return os.MkdirAll(filepath.Dir(dst), 0o700) },
		func() error { return os.WriteFile(dst, buf.Bytes(), 0o600) },
	} {
		if err := fn(); err != nil {
			t.Fatal(err)
		}
	}
	return fmt.Sprintf("%x", sha256.Sum256(buf.Bytes()))
}

// patchDocsTools copies docs-tools.sh into dir with custom SHA pins.
func patchDocsTools(t *testing.T, dir, valeSHA, rumdlSHA string) string {
	t.Helper()
	src := string(readRepoFile(t, "scripts/docs-tools.sh"))
	for name, sha := range map[string]string{
		"VALE_S": valeSHA, "RUMDL_S": rumdlSHA,
	} {
		re := regexp.MustCompile(`(?m)^(\s*` + name + `=)[0-9a-f]{64}$`)
		if len(re.FindAllString(src, -1)) != 2 {
			t.Fatalf("docs-tools.sh must have two %s pins", name)
		}
		src = re.ReplaceAllString(src, "${1}"+sha)
	}
	dst := filepath.Join(dir, "docs-tools.sh")
	if err := os.WriteFile(dst, []byte(src), 0o700); err != nil {
		t.Fatal(err)
	}
	return dst
}

// assertInstalledTool checks .cache/tools/name-ver/name+exe is 0555.
func assertInstalledTool(t *testing.T, repo, name, ver, exe,
	wantBody string) {
	t.Helper()
	p := filepath.Join(repo, ".cache", "tools", name+"-"+ver, name+exe)
	info, err := os.Stat(p)
	if err != nil {
		t.Fatalf("missing installed tool %s: %v", p, err)
	}
	got, err := os.ReadFile(p)
	if err != nil || string(got) != wantBody {
		t.Fatalf("%s body = %q (%v), want %q", name, got, err, wantBody)
	}
	perm := info.Mode().Perm()
	if perm&0o222 != 0 {
		t.Errorf("%s mode %04o must be read-only", name, perm)
	}
	if runtime.GOOS != "windows" && perm != 0o555 {
		t.Errorf("%s mode = %04o, want 0555", name, perm)
	}
}

// writeO is a curl stand-in body that writes "wrong" to its -o file.
const writeO = "while [ $# -gt 0 ]; do\n" +
	"  if [ \"$1\" = -o ]; then printf 'wrong' > \"$2\"; fi\n" +
	"  shift\ndone\n"

// servePkgsCurl logs URLs to $CURL_LOG and copies $VALE_PKG/$RUMDL_PKG.
const servePkgsCurl = "set -euo pipefail\nout=\"\" url=\"\"\n" +
	"while [ $# -gt 0 ]; do\n" +
	"  case \"$1\" in -o) out=\"$2\"; shift 2 ;;\n" +
	"    https://*) url=\"$1\"; shift ;; *) shift ;; esac\ndone\n" +
	"printf '%s\\n' \"$url\" >> \"$CURL_LOG\"\n" +
	"case \"$url\" in */vale_*) cp \"$VALE_PKG\" \"$out\" ;;\n" +
	"  */rumdl-*) cp \"$RUMDL_PKG\" \"$out\" ;; *) exit 97 ;; esac\n"

// localTarStub calls real tar from the archive folder so Windows Git
// Bash does not treat a drive letter as a remote host.
const localTarStub = "set -euo pipefail\n" +
	"self=\"$(cd \"$(dirname \"$0\")\" && pwd)\"\nnewp=\"\"\n" +
	"IFS=: read -ra dirs <<< \"$PATH\"\n" +
	"for d in \"${dirs[@]}\"; do\n" +
	"  [ \"${d%/}\" = \"$self\" ] || newp=\"${newp:+$newp:}$d\"\ndone\n" +
	"PATH=\"$newp\"\n" +
	"if [ \"${1:-}\" = -xzf ] && [ \"${3:-}\" = -C ] &&\n" +
	"   [ \"$(dirname \"$2\")\" = \"$(dirname \"$4\")\" ]; then\n" +
	"  cd \"$(dirname \"$2\")\"\n" +
	"  exec tar -xzf \"$(basename \"$2\")\" -C \"$(basename \"$4\")\"\n" +
	"fi\nexec tar \"$@\"\n"

// fakeUnzipStub unpacks test archives via tar for the MINGW branch.
const fakeUnzipStub = "set -euo pipefail\narc=\"\" dest=\"\"\n" +
	"while [ $# -gt 0 ]; do\n" +
	"  case \"$1\" in -q|-o|-oq|-qo) shift ;;\n" +
	"    -d) dest=\"$2\"; shift 2 ;; *) arc=\"$1\"; shift ;; esac\ndone\n" +
	"[ -n \"$arc\" ] && [ -n \"$dest\" ] || exit 98\nmkdir -p \"$dest\"\n" +
	"printf '%s\\n' \"$arc\" >> \"$UNZIP_LOG\"\n" +
	"cd \"$(dirname \"$arc\")\"\n" +
	"exec tar -xzf \"$(basename \"$arc\")\" -C \"$(basename \"$dest\")\"\n"

// REQ-00-154: docs-tools.sh refuses bad SHA-256 pins, failed downloads,
// and unsupported OSes, leaving no temp or tool files behind.
func TestDocsToolsScriptFailsClosed(t *testing.T) {
	t.Parallel()
	repo, out, code := runDocsTools(t, map[string]string{"curl": writeO})
	if code != 1 || !strings.Contains(out,
		"vale does not match its SHA-256 pin") {
		t.Fatalf("a wrong payload: code %d, output %q", code, out)
	}
	assertCacheEmpty(t, repo, "tools", "tmp")
	repo, out, code = runDocsTools(t, map[string]string{"curl": "exit 22\n"})
	if code == 0 || strings.Contains(out, "is ready") {
		t.Fatalf("a failed download: code %d, output %q", code, out)
	}
	assertCacheEmpty(t, repo, "tools", "tmp")
	_, out, code = runDocsTools(t, map[string]string{"uname": "echo Darwin\n"})
	if code != 1 || !strings.Contains(out, "only Windows and Linux") {
		t.Fatalf("an unsupported system: code %d, output %q", code, out)
	}
}

// REQ-00-154: docs-tools.sh skips downloading already-cached tools.
func TestDocsToolsScriptCached(t *testing.T) {
	t.Parallel()
	for uname, exe := range map[string]string{
		"Linux": "", "MINGW64_NT-10.0": ".exe",
	} {
		repo := newDocsToolsRepo(t)
		for name, ver := range map[string]string{
			"vale": "3.30.0", "rumdl": "0.4.2",
		} {
			p := filepath.Join(repo, ".cache", "tools",
				name+"-"+ver, name+exe)
			if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
				t.Fatal(err)
			}
			// A #! header marks the file executable in Git Bash too.
			if err := os.WriteFile(p, []byte("#!/bin/sh\n"),
				0o700); err != nil {
				t.Fatal(err)
			}
		}
		stubs := map[string]string{
			"uname": "echo " + uname + "\n",
			"curl":  "echo CURL_CALLED >&2\nexit 99\n",
		}
		out, code := runDocsToolsScript(t,
			repoScript(t, "docs-tools.sh"), repo, stubs)
		if code != 0 ||
			!strings.Contains(out, "vale 3.30.0 is already in place.") ||
			!strings.Contains(out, "rumdl 0.4.2 is already in place.") ||
			strings.Contains(out, "CURL_CALLED") {
			t.Fatalf("%s cached: code %d, output %q", uname, code, out)
		}
		assertCacheEmpty(t, repo, "tmp")
	}
}

// REQ-00-154: docs-tools.sh checks SHA-256, unpacks .tar.gz/.zip,
// installs vale and rumdl mode 0555, and removes temp folders.
func TestDocsToolsScriptUnpackAndInstall(t *testing.T) {
	t.Parallel()
	testDocsToolsUnpack(t, "Linux", "", false, []string{
		"vale_3.30.0_Linux_64-bit.tar.gz",
		"rumdl-v0.4.2-x86_64-unknown-linux-gnu.tar.gz",
	})
	testDocsToolsUnpack(t, "MINGW64_NT-10.0", ".exe", true, []string{
		"vale_3.30.0_Windows_64-bit.zip",
		"rumdl-v0.4.2-x86_64-pc-windows-msvc.zip",
	})
}

func testDocsToolsUnpack(t *testing.T, uname, exe string,
	useUnzip bool, wantURLs []string) {
	t.Helper()
	work, repo := t.TempDir(), newDocsToolsRepo(t)
	valeBody, rumdlBody := "#!/bin/sh\necho vale\n", "#!/bin/sh\necho rumdl\n"
	valePkg := filepath.Join(work, "vale.pkg")
	rumdlPkg := filepath.Join(work, "rumdl.pkg")
	valeSHA := writeTarGz(t, valePkg, "sub/vale"+exe, []byte(valeBody))
	rumdlSHA := writeTarGz(t, rumdlPkg, "rumdl"+exe, []byte(rumdlBody))
	script := patchDocsTools(t, work, valeSHA, rumdlSHA)
	curlLog := filepath.Join(work, "curl.log")
	unzipLog := filepath.Join(work, "unzip.log")
	stubs := map[string]string{
		"uname": "echo " + uname + "\n", "curl": servePkgsCurl,
	}
	if useUnzip {
		stubs["unzip"] = fakeUnzipStub
	} else {
		stubs["tar"] = localTarStub
	}
	env := []string{
		"VALE_PKG=" + filepath.ToSlash(valePkg),
		"RUMDL_PKG=" + filepath.ToSlash(rumdlPkg),
		"CURL_LOG=" + filepath.ToSlash(curlLog),
		"UNZIP_LOG=" + filepath.ToSlash(unzipLog),
	}
	out, code := runDocsToolsScript(t, script, repo, stubs, env...)
	if code != 0 ||
		!strings.Contains(out, "vale 3.30.0 is ready.") ||
		!strings.Contains(out, "rumdl 0.4.2 is ready.") {
		t.Fatalf("%s install: code %d, output %q", uname, code, out)
	}
	assertInstalledTool(t, repo, "vale", "3.30.0", exe, valeBody)
	assertInstalledTool(t, repo, "rumdl", "0.4.2", exe, rumdlBody)
	assertUnpackLogs(t, uname, curlLog, unzipLog, useUnzip, wantURLs)
	assertCacheEmpty(t, repo, "tmp")
}

// assertUnpackLogs checks curl URLs and MINGW unzip call count.
func assertUnpackLogs(t *testing.T, label, curlLog, unzipLog string,
	useUnzip bool, wantURLs []string) {
	t.Helper()
	gotCurl, err := os.ReadFile(curlLog)
	if err != nil {
		t.Fatalf("%s read curl log: %v", label, err)
	}
	for _, want := range wantURLs {
		if !strings.Contains(string(gotCurl), want) {
			t.Errorf("%s curl log lacks %q:\n%s", label, want, gotCurl)
		}
	}
	if !useUnzip {
		return
	}
	gotUnzip, err := os.ReadFile(unzipLog)
	if err != nil {
		t.Fatalf("%s read unzip log: %v", label, err)
	}
	if n := strings.Count(string(gotUnzip), "\n"); n != 2 {
		t.Errorf("%s unzip calls = %d, want 2:\n%s", label, n, gotUnzip)
	}
}

// REQ-00-154: docs-tools.sh fails closed on a missing binary or failed
// cp, leaving no binary, .part file, or temp folder behind.
func TestDocsToolsScriptMissingBinary(t *testing.T) {
	t.Parallel()
	failCp := "case \"${2:-}\" in\n" +
		"  *.part) printf 'part' > \"$2\"; echo CP_FAIL >&2; exit 1 ;;\n" +
		"  *) cat \"$1\" > \"$2\" ;;\nesac\n"
	for _, tc := range []struct {
		name, member, body, cpStub, want string
	}{
		{
			"missing_binary", "README.txt", "no binary\n", "",
			"DOCS FAIL: the vale package has no vale.",
		},
		{
			"copy_failure", "sub/vale", "#!/bin/sh\necho vale\n",
			failCp, "CP_FAIL",
		},
	} {
		work, repo := t.TempDir(), newDocsToolsRepo(t)
		pkg := filepath.Join(work, "vale.pkg")
		sha := writeTarGz(t, pkg, tc.member, []byte(tc.body))
		script := patchDocsTools(t, work, sha, sha)
		stubs := map[string]string{
			"uname": "echo Linux\n",
			"curl":  servePkgsCurl,
			"tar":   localTarStub,
		}
		if tc.cpStub != "" {
			stubs["cp"] = tc.cpStub
		}
		env := []string{
			"VALE_PKG=" + filepath.ToSlash(pkg),
			"RUMDL_PKG=" + filepath.ToSlash(pkg),
			"CURL_LOG=" + filepath.ToSlash(filepath.Join(work, "c.log")),
		}
		out, code := runDocsToolsScript(t, script, repo, stubs, env...)
		if code != 1 || !strings.Contains(out, tc.want) ||
			strings.Contains(out, "is ready.") {
			t.Fatalf("%s: code %d, output %q", tc.name, code, out)
		}
		dir := filepath.Join(repo, ".cache", "tools", "vale-3.30.0")
		p := filepath.Join(dir, "vale")
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Fatalf("%s: vale must not remain: %v", tc.name, err)
		}
		parts, err := filepath.Glob(filepath.Join(dir, ".*.part"))
		if err != nil || len(parts) != 0 {
			t.Fatalf("%s: part files: %v (%v)", tc.name, parts, err)
		}
		assertCacheEmpty(t, repo, "tmp")
	}
}
