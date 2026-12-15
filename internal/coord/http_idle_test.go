// SPDX-License-Identifier: Apache-2.0
package coord

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// idleSend is one request sent to an IdleWatch handler.
type idleSend struct {
	method, path, auth, origin, host string
	code                             int
}

// idleSends lists requests that fail a check, then the one that
// passes them all; the last entry must be the passing one.
func idleSends() []idleSend {
	tok := "Bearer " + httpTok
	return []idleSend{
		{"POST", "/coord", "", "", "", 401},
		{"POST", "/coord", "Bearer wrong", "", "", 401},
		{"POST", "/coord", tok, "http://evil", "", 403},
		{"POST", "/coord", tok, "", "evil:7790", 403},
		{"GET", "/coord", tok, "", "", 405},
		{"GET", pathCard, tok, "", "", 200},
		{"POST", "/coord", tok, "", "", 200},
	}
}

// Only a request that passes the Origin, Host, method, and token
// checks resets the idle clock; the clock expires at exactly idle
// time.
func TestIdleWatch(t *testing.T) {
	t0 := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	now := t0
	w := NewIdleWatch(time.Hour, func() time.Time { return now })
	h := w.Handler(boardDoer(), httpTok, DefaultAddr)
	send := func(s idleSend) {
		r := httptest.NewRequest(s.method, "http://x"+s.path,
			strings.NewReader(`{"op":"board"}`))
		r.Host = DefaultAddr
		if s.host != "" {
			r.Host = s.host
		}
		if s.auth != "" {
			r.Header.Set("Authorization", s.auth)
		}
		if s.origin != "" {
			r.Header.Set("Origin", s.origin)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, r)
		if rec.Code != s.code {
			t.Fatalf("%+v: code %d", s, rec.Code)
		}
	}
	sends := idleSends()
	now = t0.Add(50 * time.Minute)
	for _, s := range sends[:len(sends)-1] {
		send(s)
	}
	now = t0.Add(time.Hour - time.Nanosecond)
	if w.Expired() {
		t.Fatal("expired too early")
	}
	now = t0.Add(time.Hour)
	if !w.Expired() {
		t.Fatal("a refused or open call reset the clock")
	}
	send(sends[len(sends)-1])
	now = t0.Add(time.Hour + 59*time.Minute)
	if w.Expired() {
		t.Fatal("a checked call did not reset the clock")
	}
}

func TestIdleWatchRun(t *testing.T) {
	t0 := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	now := t0
	w := NewIdleWatch(time.Minute, func() time.Time {
		return now
	})
	tick := make(chan time.Time, 2)
	tick <- t0
	now = t0.Add(time.Minute)
	tick <- t0
	if !w.Run(context.Background(), tick) {
		t.Fatal("Run did not report idle")
	}
	now = t0
	w = NewIdleWatch(time.Minute, func() time.Time {
		return now
	})
	ctx, cancel := context.WithCancel(context.Background())
	tick <- t0
	go func() {
		for len(tick) > 0 {
			time.Sleep(time.Millisecond)
		}
		cancel()
	}()
	if w.Run(ctx, tick) {
		t.Fatal("Run reported idle after ctx ended")
	}
}
