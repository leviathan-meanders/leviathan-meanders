// SPDX-License-Identifier: Apache-2.0
package coord

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

// Paths the handler serves.
const (
	pathCard  = "/.well-known/agent-card.json"
	pathA2A   = "/a2a"
	pathCoord = "/coord"
)

// handler is the lm-coord HTTP front. It refuses browsers (Origin),
// DNS rebinding (Host), and calls without the bearer token.
type handler struct {
	d     Doer
	token string
	addr  string
	port  string
	seq   atomic.Uint64
	now   func() time.Time
	// passed, when set, runs for a request that passed every check
	// (Origin, Host, method, and token), before the body is read.
	passed func()
}

// NewHandler returns the HTTP handler for the Agent Card, the A2A
// JSON-RPC front at /a2a, and the plain board front at /coord.
func NewHandler(d Doer, token, addr string) http.Handler {
	return newHandler(d, token, addr, nil)
}

// newHandler builds the handler with an optional passed hook.
func newHandler(d Doer, token, addr string, passed func()) *handler {
	_, port, err := net.SplitHostPort(addr)
	if err != nil {
		// A bad addr leaves port empty, so every Host check fails
		// closed with 403; Serve refuses the addr before this anyway.
		port = ""
	}
	return &handler{d: d, token: token, addr: addr, port: port,
		now: time.Now, passed: passed}
}

// CheckLoopback refuses any address that is not a loopback IP
// literal with a port from 1 to 65535.
func CheckLoopback(addr string) error {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("address %q is not host:port; fix: use "+
			"%s", addr, DefaultAddr)
	}
	ip := net.ParseIP(host)
	if ip == nil || !ip.IsLoopback() {
		return fmt.Errorf("address %q is not a loopback IP; fix: "+
			"use 127.0.0.1 or [::1], never a name", addr)
	}
	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 {
		return fmt.Errorf("address %q has a bad port; fix: use a "+
			"port from 1 to 65535", addr)
	}
	return nil
}

// hostOK reports whether the Host header names a loopback IP literal
// with the server's port (the DNS rebinding guard).
func (h *handler) hostOK(host string) bool {
	name, port, err := net.SplitHostPort(host)
	if err != nil || port != h.port || h.port == "" {
		return false
	}
	ip := net.ParseIP(name)
	return ip != nil && ip.IsLoopback()
}

// ServeHTTP routes one request after the browser and Host guards.
func (h *handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Origin") != "" {
		httpError(w, http.StatusForbidden,
			"forbidden: browsers may not call lm-coord")
		return
	}
	if !h.hostOK(r.Host) {
		httpError(w, http.StatusForbidden,
			"forbidden: the Host header must be the loopback address")
		return
	}
	switch r.URL.Path {
	case pathCard:
		if r.Method != http.MethodGet {
			methodNotAllowed(w, http.MethodGet)
			return
		}
		writeJSON(w, http.StatusOK, AgentCard(h.addr))
	case pathA2A, pathCoord:
		h.servePost(w, r)
	default:
		httpError(w, http.StatusNotFound, "not found")
	}
}

// servePost checks the method, the token, and the body size, then
// hands the body to the A2A or the board front.
func (h *handler) servePost(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w, http.MethodPost)
		return
	}
	auth := r.Header.Get("Authorization")
	got, found := strings.CutPrefix(auth, "Bearer ")
	if !found || !TokenEqual(got, h.token) {
		httpError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	if h.passed != nil {
		h.passed()
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, MaxBody))
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			httpError(w, http.StatusRequestEntityTooLarge,
				"request body is larger than 1 MiB; fix: send less")
			return
		}
		httpError(w, http.StatusBadRequest,
			"cannot read the request body: "+err.Error())
		return
	}
	if r.URL.Path == pathA2A {
		resp := h.a2a(r.Header.Get("A2A-Version"), body)
		writeJSON(w, http.StatusOK, resp)
		return
	}
	h.serveCoord(w, body)
}

// serveCoord runs one plain board Request.
func (h *handler) serveCoord(w http.ResponseWriter, body []byte) {
	var req Request
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		httpError(w, http.StatusBadRequest, "bad request: "+
			err.Error()+"; fix: send one JSON board request")
		return
	}
	rep, err := h.d.Do(req)
	if err != nil {
		httpError(w, http.StatusInternalServerError,
			"board save failed: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, rep)
}

// methodNotAllowed answers 405 and names the allowed method.
func methodNotAllowed(w http.ResponseWriter, allow string) {
	w.Header().Set("Allow", allow)
	httpError(w, http.StatusMethodNotAllowed,
		"method not allowed; fix: use "+allow)
}

// marshalJSON encodes a reply or request; a test may swap it to
// force an encoding failure. It encodes like the state file (no HTML
// escaping), so a reply is never bigger than the saved state that
// passed the 32 MiB check, plus its frame (spec 00 E-156).
var marshalJSON = plainJSON

// plainJSON is compact JSON with HTML escaping off and no trailing
// newline.
func plainJSON(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n")), nil
}

// logWriteErr reports a reply that could not be written because the
// client went away; a test may swap it.
var logWriteErr = func(err error) {
	log.Printf("lm-coord: cannot write a reply: %v", err)
}

// httpError writes a plain-text error line.
func httpError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(code)
	if _, err := io.WriteString(w, msg+"\n"); err != nil {
		logWriteErr(err)
	}
}

// writeJSON writes v as JSON with the given status.
func writeJSON(w http.ResponseWriter, code int, v any) {
	b, err := marshalJSON(v)
	if err != nil {
		httpError(w, http.StatusInternalServerError,
			"cannot encode the reply: "+err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(code)
	if _, err := w.Write(append(b, '\n')); err != nil {
		logWriteErr(err)
	}
}

// Serve listens on the loopback addr and serves h until ctx ends,
// then shuts down within 5 seconds. A clean shutdown returns nil.
func Serve(ctx context.Context, addr string, h http.Handler) error {
	if err := CheckLoopback(addr); err != nil {
		return err
	}
	var lc net.ListenConfig
	ln, err := lc.Listen(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("cannot listen on %s: %w; fix: stop the "+
			"other program on that port or set LM_COORD_ADDR", addr,
			err)
	}
	return serveOn(ctx, ln, h)
}

// newServer sets the time and header limits the board serves with.
func newServer(h http.Handler) *http.Server {
	return &http.Server{
		Handler:           h,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    64 << 10,
	}
}

// serveOn serves h on ln until ctx ends.
func serveOn(ctx context.Context, ln net.Listener, h http.Handler) error {
	srv := newServer(h)
	done := make(chan error, 1)
	go func() { done <- srv.Serve(ln) }()
	select {
	case err := <-done:
		return fmt.Errorf("lm-coord server stopped: %w", err)
	case <-ctx.Done():
	}
	sctx, cancel := context.WithTimeout(context.Background(),
		shutdownWait)
	defer cancel()
	if err := srv.Shutdown(sctx); err != nil {
		return fmt.Errorf("lm-coord shutdown did not finish in %s: "+
			"%w; fix: stop the agents still calling it", shutdownWait,
			err)
	}
	// After Shutdown, srv.Serve always returns http.ErrServerClosed;
	// the receive only waits for the serve goroutine to end.
	<-done
	return nil
}

// shutdownWait is how long Serve waits for open calls to finish.
// Tests shorten it.
var shutdownWait = time.Duration(5_000_000_000) // 5 s

// IdleWatch stops a server that nobody uses: it records the time of
// the last request that passed every handler check (Origin, Host,
// method, and bearer token). Example: with idle 2h, a board that no
// agent called for 2 hours stops.
type IdleWatch struct {
	idle time.Duration
	now  func() time.Time
	last atomic.Int64
}

// NewIdleWatch starts the idle clock at now().
func NewIdleWatch(idle time.Duration, now func() time.Time) *IdleWatch {
	w := &IdleWatch{idle: idle, now: now}
	w.last.Store(now().UnixNano())
	return w
}

// Handler returns the NewHandler front whose checked requests reset
// the idle clock. A request refused for its Origin, Host, method, or
// token, and the open Agent Card, do not count.
func (w *IdleWatch) Handler(d Doer, token, addr string) http.Handler {
	return newHandler(d, token, addr, w.touch)
}

// touch resets the idle clock to now().
func (w *IdleWatch) touch() {
	w.last.Store(w.now().UnixNano())
}

// Expired reports whether idle time has passed since the last
// request that passed every check.
func (w *IdleWatch) Expired() bool {
	return w.now().Sub(time.Unix(0, w.last.Load())) >= w.idle
}

// Run checks Expired on every tick. It returns true when the board
// has been idle long enough, and false when ctx ends first.
func (w *IdleWatch) Run(ctx context.Context,
	tick <-chan time.Time) bool {
	for {
		select {
		case <-ctx.Done():
			return false
		case <-tick:
			if w.Expired() {
				return true
			}
		}
	}
}
