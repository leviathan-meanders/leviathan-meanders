// SPDX-License-Identifier: Apache-2.0
package coord

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// e2eRig is a real Board behind a real handler on loopback HTTP.
type e2eRig struct {
	ts    *httptest.Server
	board *Board
	saves int
	mu    sync.Mutex
	state string
}

// newE2E starts the server; the board saves to a real state file.
func newE2E(t *testing.T) *e2eRig {
	t.Helper()
	r := &e2eRig{state: filepath.Join(t.TempDir(), "state.json")}
	clock := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	save := func(st State) error {
		r.mu.Lock()
		r.saves++
		r.mu.Unlock()
		return SaveState(r.state, st)
	}
	r.board = NewBoard(State{}, "boss", 8,
		func() time.Time { return clock }, save)
	r.board.SetTestProof(passedTree)
	r.ts = httptest.NewUnstartedServer(nil)
	addr := r.ts.Listener.Addr().String()
	r.ts.Config.Handler = NewHandler(r.board, httpTok, addr)
	r.ts.Start()
	t.Cleanup(r.ts.Close)
	return r
}

// client returns a Client for the rig.
func (r *e2eRig) client() *Client {
	return &Client{Addr: r.ts.Listener.Addr().String(),
		Token: httpTok}
}

// mustDo runs req through c and fails unless the reply is OK.
func mustDo(t *testing.T, c Doer, req Request) Reply {
	t.Helper()
	rep, err := c.Do(req)
	if err != nil || !rep.OK {
		t.Fatalf("%s by %s: rep=%+v err=%v", req.Op, req.Agent,
			rep, err)
	}
	return rep
}

// mcpCalls drives ServeMCP for agent with tools/call lines and
// returns each tool result text and isError flag, in order.
func mcpCalls(t *testing.T, d Doer, agent string,
	calls ...string) []map[string]any {
	t.Helper()
	var lines []string
	for i, c := range calls {
		b, err := json.Marshal(map[string]any{"jsonrpc": "2.0",
			"id": i + 1, "method": "tools/call",
			"params": json.RawMessage(c)})
		if err != nil {
			t.Fatal(err)
		}
		lines = append(lines, string(b))
	}
	var out strings.Builder
	in := strings.NewReader(strings.Join(lines, "\n") + "\n")
	if err := ServeMCP(in, &out, d, agent); err != nil {
		t.Fatalf("ServeMCP: %v", err)
	}
	var res []map[string]any
	sc := bufio.NewScanner(strings.NewReader(out.String()))
	for sc.Scan() {
		var m struct {
			Result map[string]any `json:"result"`
		}
		if err := json.Unmarshal(sc.Bytes(), &m); err != nil {
			t.Fatalf("bad MCP line %q: %v", sc.Text(), err)
		}
		res = append(res, m.Result)
	}
	if len(res) != len(calls) {
		t.Fatalf("want %d answers, got %d: %s", len(calls),
			len(res), out.String())
	}
	return res
}

// toolErr reports the isError flag and text of one tool result.
func toolErr(t *testing.T, r map[string]any) (bool, string) {
	t.Helper()
	isErr, ok := r["isError"].(bool)
	content, ok2 := r["content"].([]any)
	if !ok || !ok2 || len(content) != 1 {
		t.Fatalf("bad tool result %v", r)
	}
	item, ok := content[0].(map[string]any)
	text, ok2 := item["text"].(string)
	if !ok || !ok2 {
		t.Fatalf("bad tool content %v", content[0])
	}
	return isErr, text
}

func TestE2EBoardOverHTTPAndMCP(t *testing.T) {
	r := newE2E(t)
	c := r.client()
	mustDo(t, c, Request{Op: "register", Agent: "boss",
		Tool: "claude"})
	add := mustDo(t, c, Request{Op: "add", Agent: "boss",
		Title: "write docs"})
	if add.Task == nil || add.Task.ID != "T1" {
		t.Fatalf("add = %+v", add)
	}
	mustDo(t, c, Request{Op: "add", Agent: "boss", Title: "other"})
	res := mcpCalls(t, c, "w1",
		`{"name":"coord_register","arguments":{"tool":"codex"}}`,
		`{"name":"coord_claim","arguments":{"task":"T1",`+
			`"paths":["docs/a.md"]}}`,
		`{"name":"coord_lock","arguments":{"lock":"commit"}}`,
		`{"name":"coord_lock","arguments":{"lock":"test",`+
			`"hard":600}}`)
	for i, m := range res {
		if isErr, text := toolErr(t, m); isErr {
			t.Fatalf("call %d failed: %s", i, text)
		}
	}
	// A second worker cannot claim the same path or take the lock.
	res = mcpCalls(t, c, "w2",
		`{"name":"coord_register","arguments":{"tool":"gemini"}}`,
		`{"name":"coord_claim","arguments":{"task":"T2",`+
			`"paths":["docs/"]}}`,
		`{"name":"coord_claim","arguments":{"task":"T2",`+
			`"paths":["internal/coord/x.go"]}}`)
	if isErr, text := toolErr(t, res[0]); isErr {
		t.Fatalf("register w2 failed: %s", text)
	}
	for _, m := range res[1:] {
		if isErr, text := toolErr(t, m); !isErr {
			t.Fatalf("claim must be refused: %s", text)
		}
	}
	e2eVerify(t, c)
	e2eFinish(t, r, c)
}

// e2eVerify checks VerifyStaged against the live board view.
func e2eVerify(t *testing.T, c *Client) {
	t.Helper()
	rep := mustDo(t, c, Request{Op: "board", Agent: "w1"})
	if rep.Board == nil || rep.Board.CoreShare < 1 {
		t.Fatalf("board = %+v", rep.Board)
	}
	git := fakeGitOut(map[string]string{
		"diff --cached": "docs/a.md\x00",
	})
	if err := VerifyStaged("r", "w1", *rep.Board, git); err != nil {
		t.Fatalf("verify w1: %v", err)
	}
	if err := VerifyStaged("r", "w2", *rep.Board, git); err == nil {
		t.Fatal("w2 holds no commit lock; verify must refuse")
	}
	bad := fakeGitOut(map[string]string{
		"diff --cached": "docs/a.md\x00README.md\x00",
	})
	err := VerifyStaged("r", "w1", *rep.Board, bad)
	if err == nil || !strings.Contains(err.Error(), "README.md") {
		t.Fatalf("outside path err = %v", err)
	}
}

// e2eFinish runs done, unlock and release and checks the saved file.
func e2eFinish(t *testing.T, r *e2eRig, c *Client) {
	t.Helper()
	res := mcpCalls(t, c, "w1",
		`{"name":"coord_done","arguments":{"task":"T1",`+
			`"text":"ready","tree":"`+okTree+`"}}`,
		`{"name":"coord_unlock","arguments":{"lock":"test"}}`,
		`{"name":"coord_unlock","arguments":{"lock":"commit"}}`,
		`{"name":"coord_release","arguments":{"task":"T1"}}`)
	for i, m := range res {
		if isErr, text := toolErr(t, m); isErr {
			t.Fatalf("finish call %d failed: %s", i, text)
		}
	}
	st, err := LoadState(r.state)
	if err != nil {
		t.Fatalf("load saved state: %v", err)
	}
	if len(st.Tasks) != 2 || st.Tasks[0].State != StateCommitted ||
		len(st.Locks) != 0 {
		t.Fatalf("saved state = %+v", st)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.saves == 0 {
		t.Fatal("the board never saved")
	}
}

func TestE2EAuthAndHost(t *testing.T) {
	r := newE2E(t)
	bad := &Client{Addr: r.ts.Listener.Addr().String(),
		Token: strings.Repeat("f", 64)}
	if _, err := bad.Do(Request{Op: "board", Agent: "a"}); err == nil {
		t.Fatal("a wrong token must be refused")
	}
	req, err := http.NewRequest(http.MethodGet,
		r.ts.URL+pathCard, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Host = "localhost:" + strings.Split(
		r.ts.Listener.Addr().String(), ":")[1]
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if cerr := resp.Body.Close(); cerr != nil {
		t.Fatal(cerr)
	}
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("a name in Host must be refused, got %d",
			resp.StatusCode)
	}
}

// fakeGitOut answers git calls by the first two args.
func fakeGitOut(out map[string]string) GitRunner {
	return func(_ string, args ...string) ([]byte, error) {
		key := strings.Join(args[:2], " ")
		return []byte(out[key]), nil
	}
}

// brokenWriter fails every write; it has no WriteString.
type brokenWriter struct{ h http.Header }

func (b brokenWriter) Header() http.Header { return b.h }

func (brokenWriter) WriteHeader(int) {}

func (brokenWriter) Write([]byte) (int, error) {
	return 0, errors.New("gone")
}

func TestEncodeAndWriteFailures(t *testing.T) {
	oldM, oldL := marshalJSON, logWriteErr
	t.Cleanup(func() { marshalJSON, logWriteErr = oldM, oldL })
	var logged []string
	logWriteErr = func(err error) { logged = append(logged, err.Error()) }
	w := brokenWriter{h: http.Header{}}
	httpError(w, http.StatusBadRequest, "x")
	writeJSON(w, http.StatusOK, map[string]int{"a": 1})
	if len(logged) != 2 {
		t.Fatalf("logged = %v", logged)
	}
	oldL(errors.New("default logger runs"))
	marshalJSON = func(any) ([]byte, error) {
		return nil, errors.New("boom")
	}
	c := &Client{Addr: DefaultAddr, Token: httpTok}
	if _, err := c.Do(Request{Op: "board"}); err == nil ||
		!strings.Contains(err.Error(), "cannot encode") {
		t.Fatalf("client encode err = %v", err)
	}
	ping := `{"jsonrpc":"2.0","id":1,"method":"ping"}`
	err := ServeMCP(strings.NewReader(ping), io.Discard, &mcpDoer{},
		"a1")
	if err == nil || !strings.Contains(err.Error(), "cannot encode") {
		t.Fatalf("mcp encode err = %v", err)
	}
	m := rpcIn{ID: json.RawMessage("1"),
		Params: json.RawMessage(`{"name":"coord_board"}`)}
	out := callTool(m, &mcpDoer{}, "a1")
	if !strings.Contains(asText(out), "cannot encode the reply") {
		t.Fatalf("callTool = %+v", out)
	}
}

// asText returns the text of a tools/call result, or "".
func asText(o rpcOut) string {
	res, ok := o.Result.(map[string]any)
	if !ok {
		return ""
	}
	items, ok := res["content"].([]map[string]any)
	if !ok || len(items) != 1 {
		return ""
	}
	if s, ok := items[0]["text"].(string); ok {
		return s
	}
	return ""
}
