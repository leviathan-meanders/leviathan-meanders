// SPDX-License-Identifier: Apache-2.0
package coord

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"syscall"
	"testing"
	"time"
)

const clientTestToken = "0123456789abcdef0123456789abcdef" +
	"0123456789abcdef0123456789abcdef"

// clientServer answers POST /coord with status and body, and records
// the request it got.
func clientServer(t *testing.T, status int, body string,
	got *Request) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost || r.URL.Path != "/coord" {
				t.Errorf("got %s %s", r.Method, r.URL.Path)
			}
			if r.Header.Get("Authorization") != "Bearer "+clientTestToken {
				t.Errorf("missing bearer token")
			}
			if got != nil {
				if err := json.NewDecoder(r.Body).Decode(got); err != nil {
					t.Errorf("decode: %v", err)
				}
			}
			w.WriteHeader(status)
			if _, err := io.WriteString(w, body); err != nil {
				t.Errorf("write: %v", err)
			}
		}))
}

func TestClientDoOK(t *testing.T) {
	var got Request
	srv := clientServer(t, http.StatusOK, `{"ok":true}`, &got)
	defer srv.Close()
	c := &Client{Addr: strings.TrimPrefix(srv.URL, "http://"),
		Token: clientTestToken}
	rep, err := c.Do(Request{Op: "board", Agent: "a1"})
	if err != nil || !rep.OK {
		t.Fatalf("Do = %+v, %v", rep, err)
	}
	if got.Op != "board" || got.Agent != "a1" {
		t.Fatalf("server got %+v", got)
	}
}

func TestClientDoErrors(t *testing.T) {
	cases := []struct {
		name, body, want string
		status           int
	}{
		{"unauthorized", "unauthorized\n",
			"refused the token", http.StatusUnauthorized},
		{"server error", "board save failed: disk\nmore",
			"answered HTTP 500: board save failed: disk",
			http.StatusInternalServerError},
		{"damaged", "not json", "damaged answer", http.StatusOK},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := clientServer(t, tc.status, tc.body, nil)
			defer srv.Close()
			c := &Client{Addr: strings.TrimPrefix(srv.URL,
				"http://"), Token: clientTestToken, HTTP: srv.Client()}
			_, err := c.Do(Request{Op: "board", Agent: "a1"})
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want %q", err, tc.want)
			}
			if strings.Contains(err.Error(), clientTestToken) {
				t.Fatalf("token leaked in %v", err)
			}
		})
	}
}

func TestClientDoUnreachable(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	addr := strings.TrimPrefix(srv.URL, "http://")
	srv.Close()
	c := &Client{Addr: addr, Token: clientTestToken}
	_, err := c.Do(Request{Op: "board", Agent: "a1"})
	if err == nil || !strings.Contains(err.Error(),
		"cannot reach lm-coord at "+addr) {
		t.Fatalf("err = %v", err)
	}
	if strings.Contains(err.Error(), clientTestToken) {
		t.Fatalf("token leaked in %v", err)
	}
}

// clientNoNet fails the test if any request is sent.
type clientNoNet struct{ t *testing.T }

func (f clientNoNet) RoundTrip(*http.Request) (*http.Response, error) {
	f.t.Errorf("a request was sent for a refused address")
	return nil, errors.New("no network")
}

func TestClientDoRefusesNonLoopback(t *testing.T) {
	for _, addr := range []string{"bad host", "localhost:7790",
		"10.0.0.1:7790", "example.invalid:7790", "127.0.0.1:0",
		"127.0.0.1", ""} {
		t.Run(addr, func(t *testing.T) {
			c := &Client{Addr: addr, Token: clientTestToken,
				HTTP: &http.Client{Transport: clientNoNet{t}}}
			_, err := c.Do(Request{Op: "board"})
			want := "is not a loopback IP; fix: unset " +
				"LM_COORD_ADDR or use " + DefaultAddr
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Fatalf("err = %v, want %q", err, want)
			}
			if strings.Contains(err.Error(), clientTestToken) {
				t.Fatalf("token leaked in %v", err)
			}
		})
	}
}

func TestClientDoIPv6Loopback(t *testing.T) {
	c := &Client{Addr: "[::1]:7790", Token: clientTestToken,
		HTTP: &http.Client{Transport: clientRT{clientBody{}}}}
	rep, err := c.Do(Request{Op: "board"})
	if err != nil || !rep.OK {
		t.Fatalf("Do = %+v, %v", rep, err)
	}
}

// clientRT returns a fixed response with the given body.
type clientRT struct{ body io.ReadCloser }

func (f clientRT) RoundTrip(*http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: http.StatusOK, Body: f.body,
		Header: http.Header{}}, nil
}

// clientBody fails on Read or Close.
type clientBody struct{ readErr, closeErr error }

func (b clientBody) Read(p []byte) (int, error) {
	if b.readErr != nil {
		return 0, b.readErr
	}
	return copy(p, `{"ok":true}`), io.EOF
}

func (b clientBody) Close() error { return b.closeErr }

func TestClientDoBodyErrors(t *testing.T) {
	boom := errors.New("boom")
	cases := []struct {
		name string
		body clientBody
		want string
	}{
		{"read", clientBody{readErr: boom}, "cannot read"},
		{"close", clientBody{closeErr: boom}, "cannot close"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := &Client{Addr: "127.0.0.1:1", Token: clientTestToken,
				HTTP: &http.Client{Transport: clientRT{tc.body}}}
			_, err := c.Do(Request{Op: "board"})
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want %q", err, tc.want)
			}
		})
	}
}

func TestFirstLine(t *testing.T) {
	if got := firstLine([]byte(" one \ntwo")); got != "one" {
		t.Fatalf("firstLine = %q", got)
	}
	if got := firstLine([]byte("only")); got != "only" {
		t.Fatalf("firstLine = %q", got)
	}
}

// clientFlaky refuses the dial for the first down calls, then
// answers ok.
type clientFlaky struct {
	down, calls int
	auths       []string
}

func (f *clientFlaky) RoundTrip(r *http.Request) (*http.Response,
	error) {
	f.calls++
	f.auths = append(f.auths, r.Header.Get("Authorization"))
	if f.calls <= f.down {
		return nil, &net.OpError{Op: "dial", Net: "tcp",
			Err: errors.New("refused")}
	}
	return &http.Response{StatusCode: http.StatusOK,
		Body:   io.NopCloser(strings.NewReader(`{"ok":true}`)),
		Header: http.Header{}}, nil
}

// flakyClient builds a client on f that records its waits.
func flakyClient(f *clientFlaky, waits *[]time.Duration) *Client {
	return &Client{Addr: "127.0.0.1:7790", Token: clientTestToken,
		HTTP:  &http.Client{Transport: f},
		sleep: func(d time.Duration) { *waits = append(*waits, d) }}
}

func TestClientStartsServerOnce(t *testing.T) {
	f := &clientFlaky{down: 3}
	var waits []time.Duration
	c := flakyClient(f, &waits)
	starts := 0
	c.Start = func() error { starts++; return nil }
	rep, err := c.Do(Request{Op: "board"})
	if err != nil || !rep.OK || starts != 1 || f.calls != 4 {
		t.Fatalf("rep %+v err %v starts %d calls %d", rep, err,
			starts, f.calls)
	}
	want := []time.Duration{100 * time.Millisecond,
		200 * time.Millisecond, 400 * time.Millisecond}
	if fmt.Sprint(waits) != fmt.Sprint(want) {
		t.Fatalf("waits %v, want %v", waits, want)
	}
}

func TestClientRetryGivesUp(t *testing.T) {
	f := &clientFlaky{down: 100}
	var waits []time.Duration
	c := flakyClient(f, &waits)
	c.RetryFor = 300 * time.Millisecond
	c.Start = func() error { return nil }
	_, err := c.Do(Request{Op: "board"})
	if err == nil || !strings.Contains(err.Error(),
		"cannot reach lm-coord") || len(waits) != 2 ||
		waits[1] != 200*time.Millisecond {
		t.Fatalf("err %v waits %v", err, waits)
	}
	f = &clientFlaky{down: 100}
	waits = nil
	c = flakyClient(f, &waits)
	c.Start = func() error { return nil }
	if _, err := c.Do(Request{Op: "board"}); err == nil {
		t.Fatal("want an error")
	}
	var sum time.Duration
	for _, w := range waits {
		sum += w
		if w > time.Second {
			t.Fatalf("wait %s is over 1 s", w)
		}
	}
	if sum != 10*time.Second {
		t.Fatalf("waited %s in all, want 10s", sum)
	}
}

func TestClientStartFails(t *testing.T) {
	var waits []time.Duration
	c := flakyClient(&clientFlaky{down: 1}, &waits)
	c.Start = func() error { return errors.New("no main checkout") }
	_, err := c.Do(Request{Op: "board"})
	if err == nil || !strings.Contains(err.Error(),
		"cannot start by itself: no main checkout") {
		t.Fatalf("err = %v", err)
	}
}

func TestClientReloadToken(t *testing.T) {
	f := &clientFlaky{}
	var waits []time.Duration
	c := flakyClient(f, &waits)
	reloads := []error{fmt.Errorf("no token (%w)", fs.ErrNotExist),
		errors.New("damaged token"), nil}
	c.Reload = func() (string, error) {
		err := reloads[0]
		reloads = reloads[1:]
		return "fresh", err
	}
	starts := 0
	c.Start = func() error { starts++; return nil }
	rep, err := c.Do(Request{Op: "board"})
	if err != nil || !rep.OK || starts != 1 || len(waits) != 2 ||
		f.auths[0] != "Bearer fresh" {
		t.Fatalf("rep %+v err %v starts %d waits %v auths %v", rep,
			err, starts, waits, f.auths)
	}
	c.Reload = func() (string, error) {
		return "", errors.New("permission denied")
	}
	_, err = c.Do(Request{Op: "board"})
	if err == nil || err.Error() != "permission denied" {
		t.Fatalf("err = %v", err)
	}
}

func TestClientRetryStopsOnOtherError(t *testing.T) {
	var waits []time.Duration
	calls := 0
	c := flakyClient(&clientFlaky{}, &waits)
	c.HTTP = &http.Client{Transport: clientFunc(func() (
		*http.Response, error) {
		calls++
		if calls == 1 {
			return nil, &net.OpError{Op: "dial",
				Err: errors.New("refused")}
		}
		return &http.Response{StatusCode: http.StatusUnauthorized,
			Body:   io.NopCloser(strings.NewReader("no")),
			Header: http.Header{}}, nil
	})}
	c.Start = func() error { return nil }
	_, err := c.Do(Request{Op: "board"})
	if err == nil || !strings.Contains(err.Error(), "refused the token") ||
		len(waits) != 1 {
		t.Fatalf("err %v waits %v", err, waits)
	}
}

// clientFunc is a RoundTripper from a function.
type clientFunc func() (*http.Response, error)

func (f clientFunc) RoundTrip(*http.Request) (*http.Response, error) {
	return f()
}

// A real refused connection triggers Start; the default sleep runs.
func TestClientRealRefused(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	addr := strings.TrimPrefix(srv.URL, "http://")
	srv.Close()
	starts := 0
	c := &Client{Addr: addr, Token: clientTestToken,
		RetryFor: time.Millisecond,
		Start:    func() error { starts++; return nil }}
	_, err := c.Do(Request{Op: "board"})
	if err == nil || starts != 1 {
		t.Fatalf("err %v starts %d", err, starts)
	}
}

func TestNeedsStart(t *testing.T) {
	cases := []struct {
		err  error
		want bool
	}{
		{fmt.Errorf("x: %w", syscall.ECONNREFUSED), true},
		{fmt.Errorf("x: %w", fs.ErrNotExist), true},
		{&net.OpError{Op: "read", Err: errors.New("reset")}, false},
		{errors.New("other"), false},
	}
	for _, tc := range cases {
		if got := needsStart(tc.err); got != tc.want {
			t.Errorf("needsStart(%v) = %v", tc.err, got)
		}
	}
	te := &tokenError{fs.ErrNotExist}
	if !errors.Is(te, fs.ErrNotExist) || te.Error() == "" {
		t.Error("tokenError must wrap")
	}
}

// TestFirstLineLeadingNewline: text that starts with a newline has an
// empty first line (issue #20 mutation boundary).
func TestFirstLineLeadingNewline(t *testing.T) {
	if got := firstLine([]byte("\nrest")); got != "" {
		t.Fatalf("firstLine = %q", got)
	}
}
