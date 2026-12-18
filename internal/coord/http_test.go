// SPDX-License-Identifier: Apache-2.0
package coord

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// httpDoer is a fake Doer that calls fn.
type httpDoer struct {
	fn func(Request) (Reply, error)
}

func (f httpDoer) Do(req Request) (Reply, error) { return f.fn(req) }

const httpTok = "0123456789abcdef0123456789abcdef" +
	"0123456789abcdef0123456789abcdef"

func TestCheckLoopback(t *testing.T) {
	cases := []struct {
		addr, want string
	}{
		{"127.0.0.1:7790", ""},
		{"127.0.0.2:1", ""},
		{"[::1]:65535", ""},
		{"localhost:7790", "not a loopback IP"},
		{"10.0.0.1:7790", "not a loopback IP"},
		{"0.0.0.0:7790", "not a loopback IP"},
		{"127.0.0.1", "not host:port"},
		{"127.0.0.1:0", "bad port"},
		{"127.0.0.1:65536", "bad port"},
		{"127.0.0.1:x", "bad port"},
	}
	for _, c := range cases {
		err := CheckLoopback(c.addr)
		if c.want == "" {
			if err != nil {
				t.Errorf("%s: unexpected error %v", c.addr, err)
			}
			continue
		}
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error %v, want %q", c.addr, err, c.want)
		}
	}
}

// errBody is a request body whose Read always fails.
type errBody struct{}

func (errBody) Read([]byte) (int, error) {
	return 0, errors.New("broken pipe")
}

type httpCase struct {
	name, method, path, host, body string
	hdr                            map[string]string
	reader                         io.Reader
	code                           int
	want                           string
}

func authHdr() map[string]string {
	return map[string]string{"Authorization": "Bearer " + httpTok}
}

func httpCases() []httpCase {
	big := strings.Repeat("x", MaxBody+1)
	good := `{"op":"board","agent":"a"}`
	return []httpCase{
		{"card", "GET", pathCard, "", "", nil, nil, 200, "lm-coord"},
		{"card v6", "GET", pathCard, "[::1]:7790", "", nil, nil, 200,
			"lm-coord"},
		{"card post", "POST", pathCard, "", "", nil, nil, 405,
			"use GET"},
		{"origin", "GET", pathCard, "", "", map[string]string{
			"Origin": "http://evil"}, nil, 403, "browsers"},
		{"name host", "GET", pathCard, "localhost:7790", "", nil, nil,
			403, "Host"},
		{"wrong port", "GET", pathCard, "127.0.0.1:1", "", nil, nil,
			403, "Host"},
		{"no port", "GET", pathCard, "127.0.0.1", "", nil, nil, 403,
			"Host"},
		{"far host", "GET", pathCard, "10.1.1.1:7790", "", nil, nil,
			403, "Host"},
		{"unknown", "GET", "/x", "", "", nil, nil, 404, "not found"},
		{"coord get", "GET", pathCoord, "", "", nil, nil, 405,
			"use POST"},
		{"no auth", "POST", pathCoord, "", good, nil, nil, 401,
			"unauthorized"},
		{"bad tok", "POST", pathCoord, "", good, map[string]string{
			"Authorization": "Bearer nope"}, nil, 401, "unauthorized"},
		{"basic", "POST", pathCoord, "", good, map[string]string{
			"Authorization": "Basic " + httpTok}, nil, 401,
			"unauthorized"},
		{"too big", "POST", pathCoord, "", big, authHdr(), nil, 413,
			"1 MiB"},
		{"read err", "POST", pathCoord, "", "", authHdr(), errBody{},
			400, "broken pipe"},
		{"bad json", "POST", pathCoord, "", "{", authHdr(), nil, 400,
			"bad request"},
		{"unknown field", "POST", pathCoord, "", `{"zap":1}`,
			authHdr(), nil, 400, "unknown field"},
		{"save fails", "POST", pathCoord, "",
			`{"op":"fail-save","agent":"a"}`, authHdr(), nil, 500,
			"board save failed: disk full"},
		{"ok", "POST", pathCoord, "", good, authHdr(), nil, 200,
			`"ok":true`},
		{"a2a", "POST", pathA2A, "", `{"jsonrpc":"2.0","id":1,` +
			`"method":"Nope"}`, map[string]string{
			"Authorization": "Bearer " + httpTok,
			"A2A-Version":   "1.0"}, nil, 200, "-32601"},
	}
}

func boardDoer() Doer {
	return httpDoer{fn: func(r Request) (Reply, error) {
		if r.Op == "fail-save" {
			return Reply{}, errors.New("disk full")
		}
		return Reply{OK: true}, nil
	}}
}

func TestHandler(t *testing.T) {
	h := NewHandler(boardDoer(), httpTok, DefaultAddr)
	for _, c := range httpCases() {
		var body io.Reader = strings.NewReader(c.body)
		if c.reader != nil {
			body = c.reader
		}
		req := httptest.NewRequest(c.method, "http://x"+c.path, body)
		req.Host = DefaultAddr
		if c.host != "" {
			req.Host = c.host
		}
		for k, v := range c.hdr {
			req.Header.Set(k, v)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != c.code {
			t.Errorf("%s: code %d, want %d", c.name, rec.Code, c.code)
		}
		if got := rec.Body.String(); !strings.Contains(got, c.want) {
			t.Errorf("%s: body %q lacks %q", c.name, got, c.want)
		}
		if strings.Contains(rec.Body.String(), httpTok) {
			t.Errorf("%s: the token leaked into the reply", c.name)
		}
	}
}

func TestNewHandlerBadAddr(t *testing.T) {
	h := NewHandler(boardDoer(), httpTok, "nonsense")
	req := httptest.NewRequest("GET", "http://x"+pathCard, nil)
	req.Host = "127.0.0.1:7790"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("code %d, want 403", rec.Code)
	}
}

func TestWriteJSONFails(t *testing.T) {
	rec := httptest.NewRecorder()
	writeJSON(rec, http.StatusOK, make(chan int))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("code %d, want 500", rec.Code)
	}
}

func freeAddr(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	if err := ln.Close(); err != nil {
		t.Fatal(err)
	}
	return addr
}

// TestServeRefusesAddr passes a context that has already ended. With
// a broken loopback check, Serve then returns at once (a Listen error,
// or a clean shutdown right after it starts) without the loopback
// refusal, so the test fails fast instead of serving on all addresses
// until the mutation run times out (issue #20).
func TestServeRefusesAddr(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := Serve(ctx, "0.0.0.0:7790", nil)
	if err == nil || !strings.Contains(err.Error(), "loopback") {
		t.Fatalf("error %v, want a loopback refusal", err)
	}
}

func TestServePortInUse(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := ln.Close(); err != nil {
			t.Error(err)
		}
	}()
	err = Serve(context.Background(), ln.Addr().String(), nil)
	if err == nil || !strings.Contains(err.Error(), "cannot listen") {
		t.Fatalf("error %v, want cannot listen", err)
	}
}

func TestServeCleanStop(t *testing.T) {
	addr := freeAddr(t)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	h := NewHandler(boardDoer(), httpTok, addr)
	go func() { done <- Serve(ctx, addr, h) }()
	var resp *http.Response
	var err error
	for range 200 {
		resp, err = http.Get("http://" + addr + pathCard)
		if err == nil {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if err != nil {
		t.Fatalf("server never answered: %v", err)
	}
	if err := resp.Body.Close(); err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("code %d, want 200", resp.StatusCode)
	}
	cancel()
	if err := <-done; err != nil {
		t.Fatalf("clean stop returned %v", err)
	}
}

func TestServeOnClosedListener(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	if err := ln.Close(); err != nil {
		t.Fatal(err)
	}
	err = serveOn(context.Background(), ln, http.NotFoundHandler())
	if err == nil || !strings.Contains(err.Error(), "stopped") {
		t.Fatalf("error %v, want server stopped", err)
	}
}

func TestServeShutdownTimeout(t *testing.T) {
	old := shutdownWait
	shutdownWait = time.Millisecond
	defer func() { shutdownWait = old }()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	entered := make(chan struct{})
	release := make(chan struct{})
	h := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		close(entered)
		<-release
	})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- serveOn(ctx, ln, h) }()
	got := make(chan error, 1)
	go func() {
		resp, err := http.Get("http://" + ln.Addr().String() + "/")
		if err == nil {
			err = resp.Body.Close()
		}
		got <- err
	}()
	<-entered
	cancel()
	err = <-done
	close(release)
	if err == nil || !strings.Contains(err.Error(), "did not finish") {
		t.Fatalf("error %v, want a shutdown timeout", err)
	}
	if err := <-got; err != nil {
		t.Logf("client saw %v after the forced stop", err)
	}
}

func TestCardJSON(t *testing.T) {
	b, err := json.Marshal(AgentCard(DefaultAddr))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "http://"+DefaultAddr+"/a2a") {
		t.Fatalf("card %s lacks the A2A url", b)
	}
}

// TestNewServerLimits pins the server time and header limits.
func TestNewServerLimits(t *testing.T) {
	s := newServer(http.NotFoundHandler())
	if s.ReadHeaderTimeout != 10*time.Second ||
		s.ReadTimeout != 30*time.Second ||
		s.WriteTimeout != 30*time.Second ||
		s.IdleTimeout != 60*time.Second ||
		s.MaxHeaderBytes != 64<<10 {
		t.Fatalf("server limits = %+v", s)
	}
}
