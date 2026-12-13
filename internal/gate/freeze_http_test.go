// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeServerCert(t *testing.T, srv *httptest.Server) string {
	t.Helper()
	b := pem.EncodeToMemory(&pem.Block{
		Type:  "CERTIFICATE",
		Bytes: srv.Certificate().Raw,
	})
	p := filepath.Join(t.TempDir(), "proxy.pem")
	if err := os.WriteFile(p, b, 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func clearProxyEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{"HTTP_PROXY", "HTTPS_PROXY",
		"http_proxy", "https_proxy"} {
		t.Setenv(k, "")
	}
}

func fakeAPIState(t *testing.T, h http.Handler) string {
	t.Helper()
	fakeGHState(t, "[]", "[]")
	clearProxyEnv(t)
	srv := httptest.NewTLSServer(h)
	t.Cleanup(srv.Close)
	oldBase := githubAPIBase
	githubAPIBase = srv.URL
	t.Cleanup(func() { githubAPIBase = oldBase })
	cert := writeServerCert(t, srv)
	t.Setenv("SSL_CERT_FILE", cert)
	return cert
}

func TestFreezeHTTPReadsRunsAndIssues(t *testing.T) {
	dir := freezeRepo(t)
	sha := originSHA(t, dir)
	runsBody := fmt.Sprintf(`{"workflow_runs":[{"id":9,"head_sha":%q,`+
		`"status":"completed","conclusion":"success"}]}`, sha)
	issuesBody := `[]`
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-tok" ||
			r.Header.Get("Accept") != "application/vnd.github+json" ||
			r.Header.Get("X-GitHub-Api-Version") != "2022-11-28" {
			http.Error(w, "bad headers", http.StatusBadRequest)
			return
		}
		if strings.HasSuffix(r.URL.Path, "/runs") &&
			r.URL.RawQuery == "branch=main&per_page=50" {
			_, _ = w.Write([]byte(runsBody))
			return
		}
		if strings.HasSuffix(r.URL.Path, "/issues") &&
			r.URL.RawQuery == "state=open&labels=ci-failure&per_page=100" {
			_, _ = w.Write([]byte(issuesBody))
			return
		}
		http.NotFound(w, r)
	})
	fakeAPIState(t, h)
	if err := CheckFreeze(dir, messageFile(t, "feat: ok\n"), false); err != nil {
		t.Fatalf("green API commit failed: %v", err)
	}
	runsBody = fmt.Sprintf(`{"workflow_runs":[{"id":10,"head_sha":%q,`+
		`"status":"completed","conclusion":"failure"}]}`, sha)
	issuesBody = `[{"number":7,"title":"[CI] x","state":"open"},` +
		`{"number":99,"title":"pr","state":"open","pull_request":{}}]`
	stage(t, dir, "internal/gate/a_test.go", "package gate\n")
	wantFreezeFail(t, dir, "feat: blocked\n", "Fixes #")
	if err := CheckFreeze(dir, messageFile(t,
		"fix: y\n\nFixes #7\n"), false); err != nil {
		t.Fatalf("valid fix commit over HTTP failed: %v", err)
	}
	runsBody = fmt.Sprintf(`{"workflow_runs":[{"id":11,"head_sha":%q,`+
		`"status":"completed","conclusion":"success"}]}`, sha)
	issuesBody = `[{"number":7,"state":"open","labels":[{"name":` +
		`"held-for-owner"}]}]`
	if err := CheckFreeze(dir, messageFile(t, "feat: held\n"), false); err != nil {
		t.Fatalf("held-for-owner over HTTP failed: %v", err)
	}
}

func TestFreezeHTTPCertValidation(t *testing.T) {
	parent := t.TempDir()
	root := filepath.Join(parent, "repo")
	vault := filepath.Join(parent, "leviathan-meanders-vault")
	for _, d := range []string{root, vault} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	inRoot := filepath.Join(root, "c.pem")
	inVault := filepath.Join(vault, "c.pem")
	for _, p := range []string{inRoot, inVault} {
		if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	cases := []struct{ path, want string }{
		{" ", "empty"},
		{"rel.pem", "relative"},
		{inRoot, "inside the worktree or vault"},
		{inVault, "inside the worktree or vault"},
		{parent, "must be a regular file"},
		{filepath.Join(parent, "missing.pem"), "SSL_CERT_FILE:"},
	}
	for _, c := range cases {
		if _, err := readCertFile(root, c.path); err == nil ||
			!strings.Contains(err.Error(), c.want) {
			t.Errorf("%q: got %v want %q", c.path, err, c.want)
		}
	}
	nonPEM := filepath.Join(parent, "bad.pem")
	if err := os.WriteFile(nonPEM, []byte("not pem"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := freezeHTTPClient(root, nonPEM); err == nil ||
		!strings.Contains(err.Error(), "no valid PEM") {
		t.Fatalf("non-PEM must fail closed: %v", err)
	}
	atCap := filepath.Join(parent, "cap.pem")
	if err := os.WriteFile(atCap, bytes.Repeat([]byte{'a'}, maxCertBytes),
		0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := readCertFile(root, atCap); err != nil ||
		len(got) != maxCertBytes {
		t.Fatalf("at maxCertBytes: len=%d err=%v", len(got), err)
	}
	pastCap := filepath.Join(parent, "over.pem")
	if err := os.WriteFile(pastCap, bytes.Repeat([]byte{'a'}, maxCertBytes+1),
		0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := readCertFile(root, pastCap); err == nil ||
		!strings.Contains(err.Error(), "over the size cap") {
		t.Fatalf("past maxCertBytes must fail closed: %v", err)
	}
}

func TestFreezeHTTPErrorsAndCaps(t *testing.T) {
	dir := freezeRepo(t)
	sha := originSHA(t, dir)
	redirHits, mode := 0, ""
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch mode {
		case "atcap":
			if strings.HasSuffix(r.URL.Path, "/issues") {
				_, _ = w.Write([]byte("[]"))
				return
			}
			head := fmt.Sprintf(`{"workflow_runs":[{"id":1,"head_sha":`+
				`%q,"status":"completed","conclusion":"success"}]}`, sha)
			_, _ = w.Write([]byte(head))
			chunk := bytes.Repeat([]byte{' '}, 64*1024)
			for rem := MaxScanBytes - len(head); rem > 0; rem -= len(chunk) {
				n := len(chunk)
				if rem < n {
					n = rem
				}
				_, _ = w.Write(chunk[:n])
			}
		case "redirect":
			if r.URL.Path == "/target" {
				redirHits++
				return
			}
			http.Redirect(w, r, "/target", http.StatusFound)
		case "status500":
			http.Error(w, "down", http.StatusInternalServerError)
		case "oversize":
			chunk := bytes.Repeat([]byte{' '}, 64*1024)
			for n := MaxScanBytes + 1; n > 0; n -= len(chunk) {
				_, _ = w.Write(chunk)
			}
		}
	})
	fakeAPIState(t, h)
	mode = "atcap"
	t.Setenv("LM_FAKE_TOKEN", strings.Repeat("a", maxTokenBytes))
	if err := CheckFreeze(dir, messageFile(t, "feat: cap\n"),
		false); err != nil {
		t.Fatalf("at maxTokenBytes / MaxScanBytes failed: %v", err)
	}
	t.Setenv("LM_FAKE_TOKEN", "")
	mode = "redirect"
	wantFreezeFail(t, dir, "feat: x\n", "HTTP 302")
	if redirHits != 0 {
		t.Fatalf("redirect target was hit %d times", redirHits)
	}
	mode = "status500"
	wantFreezeFail(t, dir, "feat: x\n", "HTTP 500")
	mode = "oversize"
	wantFreezeFail(t, dir, "feat: x\n", "over the memory cap")
}

func TestFreezeHTTPBadTokensAndFailureBranches(t *testing.T) {
	dir := freezeRepo(t)
	sha := originSHA(t, dir)
	runsCode, runsBody := http.StatusOK, "{bad"
	issuesCode, issuesBody := http.StatusOK, "[]"
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/issues") {
			w.WriteHeader(issuesCode)
			_, _ = w.Write([]byte(issuesBody))
			return
		}
		w.WriteHeader(runsCode)
		_, _ = w.Write([]byte(runsBody))
	})
	fakeAPIState(t, h)
	t.Setenv("LM_FAKE_TOKEN_EMPTY", "1")
	wantFreezeFail(t, dir, "feat: x\n", "invalid token")
	t.Setenv("LM_FAKE_TOKEN_EMPTY", "")
	t.Setenv("LM_FAKE_TOKEN", "a\nb")
	wantFreezeFail(t, dir, "feat: x\n", "invalid token")
	t.Setenv("LM_FAKE_TOKEN", strings.Repeat("a", maxTokenBytes+1))
	wantFreezeFail(t, dir, "feat: x\n", "invalid token")
	t.Setenv("LM_FAKE_TOKEN", "")
	t.Setenv("LM_FAKE_TOKEN_ERR", "1")
	wantFreezeFail(t, dir, "feat: x\n", "gh auth")
	t.Setenv("LM_FAKE_TOKEN_ERR", "")
	wantFreezeFail(t, dir, "feat: x\n", "bad JSON")
	runsBody = fmt.Sprintf(`{"workflow_runs":[{"id":1,"head_sha":%q,`+
		`"status":"completed","conclusion":"success"}]}`, sha)
	issuesCode = http.StatusInternalServerError
	wantFreezeFail(t, dir, "feat: x\n", "HTTP 500")
	issuesCode, issuesBody = http.StatusOK, "{bad"
	wantFreezeFail(t, dir, "feat: x\n", "bad JSON")
}

type errRoundTripper struct{ err error }

func (e errRoundTripper) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, e.err
}

func TestFreezeHTTPDefensivePaths(t *testing.T) {
	dir := freezeRepo(t)
	clearProxyEnv(t)
	slow := httptest.NewTLSServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			<-r.Context().Done()
		}))
	defer slow.Close()
	ctx, cancel := context.WithTimeout(context.Background(),
		40*time.Millisecond)
	defer cancel()
	c := &http.Client{Transport: slow.Client().Transport}
	if _, err := apiGet(ctx, c, "tok", "runs", slow.URL); err == nil ||
		!strings.Contains(err.Error(), "github runs took longer than") {
		t.Fatalf("direct timeout want github runs timeout, got %v", err)
	}
	if _, err := apiGet(context.Background(), c, "tok", "runs",
		"://bad"); err == nil {
		t.Fatal("invalid URL must fail closed")
	}
	tok := "secret-tok-xyz"
	rt := errRoundTripper{err: errors.New("dial " + tok)}
	if _, err := apiGet(context.Background(), &http.Client{Transport: rt},
		tok, "runs", "https://example.invalid"); err == nil ||
		!strings.Contains(err.Error(), "{REDACTED}") ||
		strings.Contains(err.Error(), tok) {
		t.Fatalf("transport err must redact token, got %v", err)
	}
	tls11 := httptest.NewUnstartedServer(http.HandlerFunc(
		func(http.ResponseWriter, *http.Request) {}))
	tls11.TLS = &tls.Config{MaxVersion: tls.VersionTLS11}
	tls11.StartTLS()
	defer tls11.Close()
	client, err := freezeHTTPClient(dir, writeServerCert(t, tls11))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := apiGet(context.Background(), client, "tok", "runs",
		tls11.URL); err == nil {
		t.Fatal("TLS 1.1 server must fail closed against TLS 1.2 min")
	}
}

func TestParseFreezeAPIJSONBounds(t *testing.T) {
	if _, err := parseAPIRuns([]byte("null")); err == nil {
		t.Fatal("null runs object must fail closed")
	}
	if _, err := parseAPIRuns([]byte(`{"workflow_runs":null}`)); err == nil {
		t.Fatal("null workflow_runs must fail closed")
	}
	if _, err := parseAPIRuns([]byte(`{bad`)); err == nil {
		t.Fatal("bad runs JSON must fail closed")
	}
	if _, err := parseAPIIssues([]byte("null")); err == nil {
		t.Fatal("null issues array must fail closed")
	}
	if _, err := parseAPIIssues([]byte("{}")); err == nil {
		t.Fatal("object issues JSON must fail closed")
	}
	makeItems := func(n int) []byte {
		parts := make([]string, n)
		for i := range parts {
			pr := "null"
			if i%2 == 1 {
				pr = "{}"
			}
			parts[i] = fmt.Sprintf(`{"number":%d,"state":"open",`+
				`"pull_request":%s}`, i+1, pr)
		}
		return []byte("[" + strings.Join(parts, ",") + "]")
	}
	got, err := parseAPIIssues(makeItems(99))
	if err != nil || len(got) != 50 {
		t.Fatalf("99 items: len=%d err=%v", len(got), err)
	}
	if _, err := parseAPIIssues(makeItems(100)); err == nil ||
		!strings.Contains(err.Error(), "close the old ones") {
		t.Fatalf("100 items must fail closed, got %v", err)
	}
}
