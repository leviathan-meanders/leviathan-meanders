// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const (
	maxCertBytes  = 2 << 20
	maxTokenBytes = 4096
)

var githubAPIBase = "https://api.github.com"

type apiRunsResp struct {
	WorkflowRuns []apiRun `json:"workflow_runs"`
}

type apiRun struct {
	ID         int64  `json:"id"`
	HeadSHA    string `json:"head_sha"`
	Status     string `json:"status"`
	Conclusion string `json:"conclusion"`
	CreatedAt  string `json:"created_at"`
	Event      string `json:"event"`
}

type apiIssue struct {
	Number      int             `json:"number"`
	Title       string          `json:"title"`
	State       string          `json:"state"`
	Labels      []ghLabel       `json:"labels"`
	PullRequest json.RawMessage `json:"pull_request"`
}

// readFreezeAPI reads heavy runs and open ci-failure issues over
// HTTPS when SSL_CERT_FILE is set (Go on Windows ignores that var in gh).
func readFreezeAPI(ctx context.Context, root, certPath string,
	st *freezeState) error {
	client, err := freezeHTTPClient(root, certPath)
	if err != nil {
		return err
	}
	defer client.CloseIdleConnections()
	token, err := ghAuthToken(ctx, root)
	if err != nil {
		return err
	}
	runsURL := githubAPIBase + "/repos/" + st.Repo +
		"/actions/workflows/heavy.yml/runs?branch=main&per_page=50"
	rawRuns, err := apiGet(ctx, client, token, "runs", runsURL)
	if err != nil {
		return err
	}
	runs, err := parseAPIRuns(rawRuns)
	if err != nil {
		return err
	}
	issuesURL := githubAPIBase + "/repos/" + st.Repo +
		"/issues?state=open&labels=ci-failure&per_page=100"
	rawIssues, err := apiGet(ctx, client, token, "issues", issuesURL)
	if err != nil {
		return err
	}
	issues, err := parseAPIIssues(rawIssues)
	if err != nil {
		return err
	}
	st.Runs, st.Issues = runs, issues
	return nil
}

func ghAuthToken(ctx context.Context, root string) (string, error) {
	raw, err := ghRead(ctx, root, "auth", "token")
	if err != nil {
		return "", err
	}
	token := strings.TrimSpace(string(raw))
	if token == "" || len(token) > maxTokenBytes ||
		strings.ContainsAny(token, "\r\n") {
		return "", fmt.Errorf("the freeze cannot read GitHub: " +
			"gh auth token returned an invalid token; " +
			"no commit or push is made")
	}
	return token, nil
}

func freezeHTTPClient(root, certPath string) (*http.Client, error) {
	pemData, err := readCertFile(root, certPath)
	if err != nil {
		return nil, err
	}
	pool, err := x509.SystemCertPool()
	if err != nil || pool == nil {
		return nil, fmt.Errorf("the freeze cannot read GitHub: " +
			"system certificate pool is unreadable; " +
			"no commit or push is made")
	}
	if !pool.AppendCertsFromPEM(pemData) {
		return nil, fmt.Errorf("the freeze cannot read GitHub: " +
			"SSL_CERT_FILE has no valid PEM certificate; " +
			"no commit or push is made")
	}
	tr := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		TLSClientConfig: &tls.Config{
			RootCAs:    pool,
			MinVersion: tls.VersionTLS12,
		},
	}
	return &http.Client{
		Transport: tr,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}, nil
}

func readCertFile(root, certPath string) ([]byte, error) {
	if strings.TrimSpace(certPath) == "" {
		return nil, fmt.Errorf("the freeze cannot read GitHub: " +
			"SSL_CERT_FILE is empty; no commit or push is made")
	}
	if !filepath.IsAbs(certPath) {
		return nil, fmt.Errorf("the freeze cannot read GitHub: " +
			"SSL_CERT_FILE path is relative; " +
			"no commit or push is made")
	}
	if insideTool(root, certPath) {
		return nil, fmt.Errorf("the freeze cannot read GitHub: " +
			"SSL_CERT_FILE is inside the worktree or vault; " +
			"no commit or push is made")
	}
	info, err := os.Stat(certPath)
	if err != nil {
		return nil, fmt.Errorf("the freeze cannot read GitHub: "+
			"SSL_CERT_FILE: %v; no commit or push is made", err)
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("the freeze cannot read GitHub: " +
			"SSL_CERT_FILE must be a regular file; " +
			"no commit or push is made")
	}
	f, err := os.Open(certPath)
	if err != nil {
		return nil, fmt.Errorf("the freeze cannot read GitHub: "+
			"SSL_CERT_FILE: %v; no commit or push is made", err)
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxCertBytes+1))
	if err != nil {
		return nil, fmt.Errorf("the freeze cannot read GitHub: "+
			"SSL_CERT_FILE: %v; no commit or push is made", err)
	}
	if len(data) > maxCertBytes {
		return nil, fmt.Errorf("the freeze cannot read GitHub: " +
			"SSL_CERT_FILE is over the size cap; " +
			"no commit or push is made")
	}
	return data, nil
}

func apiGet(ctx context.Context, client *http.Client, token, what,
	rawURL string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, freezeFail(ctx, "github "+what, redactCreds(err.Error()))
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", "leviathan-meanders-gate")
	resp, err := client.Do(req)
	if err != nil {
		msg := strings.ReplaceAll(err.Error(), token, "{REDACTED}")
		return nil, freezeFail(ctx, "github "+what, redactCreds(msg))
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, freezeFail(ctx, "github "+what,
			fmt.Sprintf("HTTP %d", resp.StatusCode))
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, MaxScanBytes+1))
	if err != nil {
		msg := strings.ReplaceAll(err.Error(), token, "{REDACTED}")
		return nil, freezeFail(ctx, "github "+what, redactCreds(msg))
	}
	if len(body) > MaxScanBytes {
		return nil, fmt.Errorf("the freeze cannot read the state: "+
			"github %s output is over the memory cap", what)
	}
	return body, nil
}

func parseAPIRuns(raw []byte) ([]ghRun, error) {
	var resp apiRunsResp
	if err := json.Unmarshal(raw, &resp); err != nil ||
		resp.WorkflowRuns == nil {
		return nil, fmt.Errorf("the freeze cannot read the heavy " +
			"runs: GitHub returned bad JSON")
	}
	out := make([]ghRun, 0, len(resp.WorkflowRuns))
	for _, r := range resp.WorkflowRuns {
		out = append(out, ghRun{
			DatabaseID: r.ID,
			HeadSHA:    r.HeadSHA,
			Status:     r.Status,
			Conclusion: r.Conclusion,
			CreatedAt:  r.CreatedAt,
			Event:      r.Event,
		})
	}
	return out, nil
}

func parseAPIIssues(raw []byte) ([]ghIssue, error) {
	var rawIssues []apiIssue
	if err := json.Unmarshal(raw, &rawIssues); err != nil ||
		rawIssues == nil {
		return nil, fmt.Errorf("the freeze cannot read the issues: " +
			"GitHub returned bad JSON")
	}
	if len(rawIssues) >= 100 {
		return nil, fmt.Errorf("the freeze cannot read every open " +
			"ci-failure issue; close the old ones first")
	}
	out := make([]ghIssue, 0, len(rawIssues))
	for _, it := range rawIssues {
		pr := bytes.TrimSpace(it.PullRequest)
		if len(pr) > 0 && string(pr) != "null" {
			continue
		}
		out = append(out, ghIssue{
			Number: it.Number,
			Title:  it.Title,
			State:  strings.ToUpper(it.State),
			Labels: it.Labels,
		})
	}
	return out, nil
}
