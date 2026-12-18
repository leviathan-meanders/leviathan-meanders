// SPDX-License-Identifier: Apache-2.0
package coord

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fuzzBoard is a fresh in-memory board that never writes a file.
func fuzzBoard() *Board {
	at := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	return NewBoard(State{}, "claude", 8, func() time.Time { return at },
		func(State) error { return nil })
}

// FuzzCleanPath: a cleaned path never escapes the repository, and
// cleaning it again gives the same path.
func FuzzCleanPath(f *testing.F) {
	for _, s := range []string{"docs/a.md", "../x", "C:/x", "a\\b",
		"con.txt", "a/./b", "", "PROGRA~1/x", "a//b/"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, p string) {
		c, err := CleanPath(p)
		if err != nil {
			return
		}
		if strings.HasPrefix(c, "/") || strings.Contains(c, "..") ||
			strings.Contains(c, "\\") {
			t.Fatalf("%q cleaned to an unsafe %q", p, c)
		}
		if again, err := CleanPath(c); err != nil || again != c {
			t.Fatalf("%q: not stable: %q %v", c, again, err)
		}
		_ = IsProtected(c)
	})
}

// FuzzLoadState: any state file loads or is refused with an error;
// it never panics, and a loaded state has its maps.
func FuzzLoadState(f *testing.F) {
	f.Add([]byte(`{"agents":{},"locks":{}}`))
	f.Add([]byte(`{"tasks":[{"id":"T1"}]}`))
	f.Add([]byte(`null`))
	f.Fuzz(func(t *testing.T, data []byte) {
		p := filepath.Join(t.TempDir(), "state.json")
		if err := os.WriteFile(p, data, 0o600); err != nil {
			t.Fatal(err)
		}
		st, err := LoadState(p)
		if err == nil && (st.Agents == nil || st.Locks == nil) {
			t.Fatal("a loaded state must have its maps")
		}
	})
}

// FuzzServeCoord: any POST body gets a JSON answer with a 2xx or 4xx
// code, never a panic or a 5xx from bad input.
func FuzzServeCoord(f *testing.F) {
	f.Add("/coord", []byte(`{"tool":"coord_board","agent":"a"}`))
	f.Add("/coord", []byte(`{"tool":"coord_claim","agent":"a",`+
		`"task":"T1","paths":["../x"]}`))
	f.Add("/a2a", []byte(`{"jsonrpc":"2.0","id":1,"method":"x"}`))
	f.Add("/coord", []byte(`{`))
	f.Fuzz(func(t *testing.T, path string, body []byte) {
		if path != pathCoord {
			path = pathA2A
		}
		h := newHandler(fuzzBoard(), "tok", "127.0.0.1:7790", nil)
		r := httptest.NewRequest(http.MethodPost, path,
			bytes.NewReader(body))
		r.Host = "127.0.0.1:7790"
		r.Header.Set("Authorization", "Bearer tok")
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code >= 500 {
			t.Fatalf("%s %q: code %d: %s", path, body, w.Code,
				w.Body.String())
		}
	})
}

// FuzzServeMCP: any stdin lines end without a panic or server error.
func FuzzServeMCP(f *testing.F) {
	f.Add([]byte(`{"jsonrpc":"2.0","id":1,"method":"initialize"}` + "\n"))
	f.Add([]byte(`{"jsonrpc":"2.0","id":2,"method":"tools/call",` +
		`"params":{"name":"coord_board","arguments":{}}}` + "\n"))
	f.Add([]byte("not json\n\n{}\n"))
	f.Fuzz(func(t *testing.T, in []byte) {
		err := ServeMCP(bytes.NewReader(in), io.Discard,
			fuzzBoard(), "a")
		if err != nil && !strings.Contains(err.Error(),
			"cannot read MCP input") {
			t.Fatalf("ServeMCP: %v", err)
		}
	})
}
