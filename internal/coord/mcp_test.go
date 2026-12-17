// SPDX-License-Identifier: Apache-2.0
package coord

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

// mcpDoer records requests and answers with rep and err.
type mcpDoer struct {
	got []Request
	rep Reply
	err error
}

func (d *mcpDoer) Do(req Request) (Reply, error) {
	d.got = append(d.got, req)
	return d.rep, d.err
}

// mcpRun feeds lines to ServeMCP and decodes every answer line.
func mcpRun(t *testing.T, d Doer, lines ...string) []map[string]any {
	t.Helper()
	in := strings.NewReader(strings.Join(lines, "\n") + "\n")
	var out bytes.Buffer
	if err := ServeMCP(in, &out, d, "a1"); err != nil {
		t.Fatalf("ServeMCP: %v", err)
	}
	var res []map[string]any
	for _, l := range strings.Split(strings.TrimSpace(out.String()),
		"\n") {
		if l == "" {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(l), &m); err != nil {
			t.Fatalf("bad answer %q: %v", l, err)
		}
		res = append(res, m)
	}
	return res
}

// mcpOne runs one line and returns its single answer.
func mcpOne(t *testing.T, d Doer, line string) map[string]any {
	t.Helper()
	res := mcpRun(t, d, line)
	if len(res) != 1 {
		t.Fatalf("want 1 answer, got %v", res)
	}
	return res[0]
}

// mcpCode returns the error code of an answer, or 0.
func mcpCode(m map[string]any) int {
	e, ok := m["error"].(map[string]any)
	if !ok {
		return 0
	}
	c, ok := e["code"].(float64)
	if !ok {
		return 0
	}
	return int(c)
}

func TestMCPInitialize(t *testing.T) {
	cases := []struct{ params, want string }{
		{`{"protocolVersion":"2024-11-05"}`, "2024-11-05"},
		{`{"protocolVersion":"2025-03-26"}`, "2025-03-26"},
		{`{"protocolVersion":"1999-01-01"}`, mcpVersion},
		{`"bad"`, mcpVersion},
	}
	for _, tc := range cases {
		m := mcpOne(t, &mcpDoer{}, `{"jsonrpc":"2.0","id":1,`+
			`"method":"initialize","params":`+tc.params+`}`)
		r, ok := m["result"].(map[string]any)
		if !ok || r["protocolVersion"] != tc.want {
			t.Fatalf("initialize %s = %v", tc.params, m)
		}
		info, ok := r["serverInfo"].(map[string]any)
		if !ok || info["name"] != "lm-coord" {
			t.Fatalf("serverInfo = %v", r["serverInfo"])
		}
	}
}

func TestMCPBasics(t *testing.T) {
	res := mcpRun(t, &mcpDoer{},
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		"",
		`{"jsonrpc":"2.0","id":"p","method":"ping"}`,
		`{bad json`,
		`{"jsonrpc":"1.0","id":2,"method":"ping"}`,
		`{"jsonrpc":"2.0","id":3}`,
		`{"jsonrpc":"2.0","id":4,"method":"resources/list"}`)
	if len(res) != 5 {
		t.Fatalf("want 5 answers, got %v", res)
	}
	if res[0]["id"] != "p" || res[0]["result"] == nil {
		t.Fatalf("ping = %v", res[0])
	}
	if mcpCode(res[1]) != rpcParse || res[1]["id"] != nil {
		t.Fatalf("bad json = %v", res[1])
	}
	if _, has := res[1]["id"]; !has {
		t.Fatalf("parse error must carry id null: %v", res[1])
	}
	for i, want := range []int{rpcInvalidRequest, rpcInvalidRequest,
		rpcNoMethod} {
		if got := mcpCode(res[i+2]); got != want {
			t.Fatalf("answer %d code = %d, want %d", i+2, got, want)
		}
	}
}

func TestMCPToolsList(t *testing.T) {
	m := mcpOne(t, &mcpDoer{},
		`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	r, ok := m["result"].(map[string]any)
	if !ok {
		t.Fatalf("tools/list = %v", m)
	}
	tools, ok := r["tools"].([]any)
	if !ok || len(tools) != len(toolSpecs) {
		t.Fatalf("tools = %v", r["tools"])
	}
	for i, x := range tools {
		tool, ok := x.(map[string]any)
		if !ok || tool["name"] != toolSpecs[i].name ||
			tool["description"] == "" {
			t.Fatalf("tool %d = %v", i, x)
		}
		s, ok := tool["inputSchema"].(map[string]any)
		if !ok || s["type"] != "object" {
			t.Fatalf("schema %d = %v", i, tool["inputSchema"])
		}
		props, ok := s["properties"].(map[string]any)
		if !ok || len(props) != len(toolSpecs[i].args) {
			t.Fatalf("properties %d = %v", i, s["properties"])
		}
	}
}

// mcpCall builds a tools/call line.
func mcpCall(name, args string) string {
	return `{"jsonrpc":"2.0","id":9,"method":"tools/call",` +
		`"params":{"name":"` + name + `","arguments":` + args + `}}`
}

// mcpResult returns the text and isError of a tools/call answer.
func mcpResult(t *testing.T, m map[string]any) (string, bool) {
	t.Helper()
	r, ok := m["result"].(map[string]any)
	if !ok {
		t.Fatalf("no result: %v", m)
	}
	content, ok := r["content"].([]any)
	if !ok || len(content) != 1 {
		t.Fatalf("content = %v", r["content"])
	}
	item, ok := content[0].(map[string]any)
	if !ok || item["type"] != "text" {
		t.Fatalf("item = %v", content[0])
	}
	text, ok := item["text"].(string)
	isErr, ok2 := r["isError"].(bool)
	if !ok || !ok2 {
		t.Fatalf("result = %v", r)
	}
	return text, isErr
}

func TestMCPToolsCall(t *testing.T) {
	d := &mcpDoer{rep: Reply{OK: true}}
	m := mcpOne(t, d, mcpCall("coord_claim",
		`{"task":"T1","paths":["a/"],"agent":"evil"}`))
	text, isErr := mcpResult(t, m)
	if isErr || !strings.Contains(text, `"ok":true`) {
		t.Fatalf("claim = %q %v", text, isErr)
	}
	want := Request{Op: "claim", Agent: "a1", Task: "T1",
		Paths: []string{"a/"}}
	if len(d.got) != 1 || d.got[0].Op != want.Op ||
		d.got[0].Agent != "a1" || d.got[0].Task != "T1" ||
		len(d.got[0].Paths) != 1 || d.got[0].Paths[0] != "a/" {
		t.Fatalf("request = %+v, want %+v", d.got, want)
	}
	d.rep = Reply{OK: false, Error: "no task T1"}
	text, isErr = mcpResult(t, mcpOne(t, d,
		mcpCall("coord_board", "null")))
	if !isErr || !strings.Contains(text, "no task T1") ||
		d.got[1].Op != "board" {
		t.Fatalf("refused = %q %v %+v", text, isErr, d.got)
	}
}

func TestMCPToolsCallErrors(t *testing.T) {
	cases := []struct{ name, line, want string }{
		{"unknown tool", mcpCall("coord_x", "{}"), "unknown tool"},
		{"bad args", mcpCall("coord_lock", `{"hard":"x"}`),
			"bad arguments for coord_lock"},
		{"do error", mcpCall("coord_heartbeat", "{}"), "disk full"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := &mcpDoer{err: errors.New("disk full")}
			text, isErr := mcpResult(t, mcpOne(t, d, tc.line))
			if !isErr || !strings.Contains(text, tc.want) {
				t.Fatalf("got %q %v, want %q", text, isErr, tc.want)
			}
		})
	}
	m := mcpOne(t, &mcpDoer{},
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":7}`)
	if mcpCode(m) != rpcInvalidParams {
		t.Fatalf("bad params = %v", m)
	}
}

// failWriter fails every write.
type failWriter struct{}

func (failWriter) Write([]byte) (int, error) {
	return 0, errors.New("closed")
}

func TestMCPIOErrors(t *testing.T) {
	in := strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"ping"}`)
	err := ServeMCP(in, failWriter{}, &mcpDoer{}, "a1")
	if err == nil || !strings.Contains(err.Error(), "cannot write") {
		t.Fatalf("write err = %v", err)
	}
	big := strings.NewReader(strings.Repeat("x", MaxBody+1))
	var out bytes.Buffer
	err = ServeMCP(big, &out, &mcpDoer{}, "a1")
	if err == nil || !strings.Contains(err.Error(), "cannot read") {
		t.Fatalf("read err = %v", err)
	}
}

func TestMCPHelpers(t *testing.T) {
	if _, ok := findTool("nope"); ok {
		t.Fatal("findTool found nope")
	}
	if n := toolNames(); len(n) != len(toolSpecs) ||
		n[0] != "coord_board" {
		t.Fatalf("toolNames = %v", n)
	}
	for _, s := range toolSpecs {
		for _, a := range s.args {
			if argSchemas[a] == nil {
				t.Fatalf("%s: no schema for %s", s.name, a)
			}
		}
	}
}

func TestMCPCoordinatorTools(t *testing.T) {
	d := &mcpDoer{rep: Reply{OK: true}}
	mcpOne(t, d, `{"jsonrpc":"2.0","id":1,"method":"tools/call",`+
		`"params":{"name":"coord_add","arguments":`+
		`{"title":"Docs commit","queue":"4"}}}`)
	mcpOne(t, d, `{"jsonrpc":"2.0","id":2,"method":"tools/call",`+
		`"params":{"name":"coord_cancel","arguments":{"task":"T1"}}}`)
	mcpOne(t, d, `{"jsonrpc":"2.0","id":3,"method":"tools/call",`+
		`"params":{"name":"coord_fail","arguments":`+
		`{"task":"T2","text":"build broke"}}}`)
	want := []Request{
		{Op: "add", Agent: "a1", Title: "Docs commit", Queue: "4"},
		{Op: "cancel", Agent: "a1", Task: "T1"},
		{Op: "fail", Agent: "a1", Task: "T2", Text: "build broke"},
	}
	if len(d.got) != len(want) {
		t.Fatalf("got %d requests, want %d", len(d.got), len(want))
	}
	for i, w := range want {
		g := d.got[i]
		if g.Op != w.Op || g.Agent != w.Agent || g.Title != w.Title ||
			g.Queue != w.Queue || g.Task != w.Task || g.Text != w.Text {
			t.Errorf("request %d = %+v, want %+v", i, g, w)
		}
	}
}

// TestToolListRequired lists "required" only for tools that have
// required arguments (issue #20 mutation boundary).
func TestToolListRequired(t *testing.T) {
	for i, tool := range toolList() {
		schema, ok := tool["inputSchema"].(map[string]any)
		if !ok {
			t.Fatalf("tool %d has no schema", i)
		}
		_, has := schema["required"]
		if has != (len(toolSpecs[i].required) > 0) {
			t.Errorf("tool %s: required listed = %v",
				toolSpecs[i].name, has)
		}
	}
}
