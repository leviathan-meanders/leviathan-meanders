// SPDX-License-Identifier: Apache-2.0
package coord

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

// a2aBoard is a fake board for the A2A tests. Agent "ghost" is not
// registered; agent "broke" fails every save; a cancel of task T2 is
// refused; a cancel of T3 returns no task.
func a2aBoard(r Request) (Reply, error) {
	switch {
	case r.Agent == "broke":
		return Reply{}, errors.New("disk full")
	case r.Agent == "ghost":
		return Reply{Error: "agent ghost is not registered"}, nil
	case r.Op == "board":
		return Reply{OK: true, Board: &View{Tasks: []Task{
			{ID: "T1", Title: "one", State: StateClaimed,
				Owner: "a", Paths: []string{"x/"}},
			{ID: "T2", Title: "two", State: StateCommitted},
			{ID: "T3", Title: "three", State: StateOpen},
		}}}, nil
	case r.Op == "cancel" && r.Agent == "nosave":
		return Reply{}, errors.New("disk full")
	case r.Op == "cancel" && r.Task == "T2":
		return Reply{Error: "task T2 is committed"}, nil
	case r.Op == "cancel" && r.Task == "T3":
		return Reply{OK: true}, nil
	case r.Op == "cancel":
		return Reply{OK: true, Task: &Task{ID: r.Task,
			State: StateCancelled}}, nil
	}
	return Reply{OK: true, Error: r.Agent + ":" + r.Op}, nil
}

// nosave passes the board op but fails the cancel save.
func a2aDo(r Request) (Reply, error) {
	if r.Agent == "nosave" && r.Op == "board" {
		r.Agent = "a"
	}
	return a2aBoard(r)
}

func a2aHandler() *handler {
	h, ok := NewHandler(httpDoer{fn: a2aDo}, httpTok,
		DefaultAddr).(*handler)
	if !ok {
		return nil
	}
	h.now = func() time.Time {
		return time.Date(2026, 12, 15, 1, 2, 3, 0, time.UTC)
	}
	return h
}

func rpc(method, params string) string {
	return `{"jsonrpc":"2.0","id":7,"method":"` + method +
		`","params":` + params + `}`
}

func send(data, meta string) string {
	return rpc("SendMessage", `{"message":{"messageId":"m1",`+
		`"role":"ROLE_USER","parts":[{"text":"hi"},{"data":`+data+
		`}],"metadata":`+meta+`}}`)
}

type a2aCase struct {
	name, version, body string
	code                int
	want                string
}

func a2aCases() []a2aCase {
	ag := func(a string) string { return `{"agent":"` + a + `"}` }
	task := func(id, a string) string {
		return `{"id":"` + id + `","metadata":` + ag(a) + `}`
	}
	return []a2aCase{
		{"not json", "1.0", "{", codeParse, ""},
		{"batch", "1.0", "[]", codeInvalidRequest, ""},
		{"old rpc", "1.0", `{"jsonrpc":"1.0","method":"x"}`,
			codeInvalidRequest, ""},
		{"no method", "1.0", `{"jsonrpc":"2.0","id":1}`,
			codeInvalidRequest, ""},
		{"no version", "", rpc("GetTask", "{}"), codeVersion, ""},
		{"old version", "0.3", rpc("GetTask", "{}"), codeVersion, ""},
		{"stream", "1.0", rpc("SendStreamingMessage", "{}"),
			codeUnsupported, ""},
		{"card ext", "1.0", rpc("GetExtendedAgentCard", "{}"),
			codeUnsupported, ""},
		{"unknown", "1.0", rpc("Zap", "{}"), codeNoMethod, ""},
		{"send params", "1.0", rpc("SendMessage", `"x"`),
			codeInvalidParams, ""},
		{"send no data", "1.0", send(`"text"`, ag("a")),
			codeInvalidParams, "no data part"},
		{"send unknown", "1.0", send(`{"zap":1}`, ag("a")),
			codeInvalidParams, "unknown field"},
		{"send meta", "1.0", send(`{"op":"note"}`, ag("bob")), 0,
			`"error":"bob:note"`},
		{"send data agent", "1.0",
			send(`{"op":"note","agent":"cat"}`, ag("bob")), 0,
			`"error":"cat:note"`},
		{"send save", "1.0", send(`{"op":"note"}`, ag("broke")),
			codeInternal, "board save failed"},
		{"get params", "1.0", rpc("GetTask", `"x"`),
			codeInvalidParams, ""},
		{"get save", "1.0", rpc("GetTask", task("T1", "broke")),
			codeInternal, "disk full"},
		{"get refused", "1.0", rpc("GetTask", task("T1", "ghost")),
			codeInvalidParams, "not registered"},
		{"get missing", "1.0", rpc("GetTask", task("T9", "a")),
			codeTaskNotFound, "no task T9"},
		{"get ok", "1.0", rpc("GetTask", task("T1", "a")), 0,
			`"state":"TASK_STATE_WORKING"`},
		{"list params", "1.0", rpc("ListTasks", `"x"`),
			codeInvalidParams, ""},
		{"list refused", "1.0", rpc("ListTasks", `{"metadata":`+
			ag("ghost")+`}`), codeInvalidParams, "not registered"},
		{"list ok", "1.0", rpc("ListTasks", `{"metadata":`+ag("a")+
			`}`), 0, `"totalSize":3`},
		{"cancel missing", "1.0", rpc("CancelTask", task("T9", "a")),
			codeTaskNotFound, ""},
		{"cancel save", "1.0", rpc("CancelTask", task("T1",
			"nosave")), codeInternal, "disk full"},
		{"cancel refused", "1.0", rpc("CancelTask", task("T2", "a")),
			codeNotCancelable, "task T2 is committed"},
		{"cancel ok", "1.0", rpc("CancelTask", task("T1", "a")), 0,
			"TASK_STATE_CANCELED"},
		{"cancel no task", "1.0", rpc("CancelTask", task("T3", "a")),
			0, "TASK_STATE_CANCELED"},
	}
}

func TestA2A(t *testing.T) {
	h := a2aHandler()
	for _, c := range a2aCases() {
		resp := h.a2a(c.version, []byte(c.body))
		b, err := json.Marshal(resp)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		got := string(b)
		if c.code == 0 && resp.Error != nil {
			t.Errorf("%s: unexpected error %s", c.name, got)
		}
		if c.code != 0 && (resp.Error == nil ||
			resp.Error.Code != c.code) {
			t.Errorf("%s: got %s, want code %d", c.name, got, c.code)
		}
		if !strings.Contains(got, c.want) {
			t.Errorf("%s: %s lacks %q", c.name, got, c.want)
		}
		if !strings.Contains(got, `"jsonrpc":"2.0"`) {
			t.Errorf("%s: %s is not JSON-RPC 2.0", c.name, got)
		}
	}
}

func TestA2ASendMessageIDs(t *testing.T) {
	h := a2aHandler()
	body := []byte(send(`{"op":"board","agent":"a"}`, `{}`))
	for _, want := range []string{"lm-coord-1", "lm-coord-2"} {
		b, err := json.Marshal(h.a2a("1.0", body))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(b), `"messageId":"`+want+`"`) ||
			!strings.Contains(string(b), `"role":"ROLE_AGENT"`) {
			t.Fatalf("reply %s lacks %s", b, want)
		}
	}
}

func TestA2ATaskShape(t *testing.T) {
	h := a2aHandler()
	b, err := json.Marshal(h.a2aTask(Task{ID: "T5", Title: "t",
		Queue: "q", State: StateOpen}))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"contextId":"lm-coord","id":"T5","metadata":{"owner":` +
		`"","paths":[],"queue":"q","title":"t"},"status":{"state":` +
		`"TASK_STATE_SUBMITTED","timestamp":"2026-12-15T01:02:03Z"}}`
	if string(b) != want {
		t.Fatalf("task %s, want %s", b, want)
	}
}

func TestA2AState(t *testing.T) {
	cases := map[string]string{
		StateOpen:      "TASK_STATE_SUBMITTED",
		StateClaimed:   "TASK_STATE_WORKING",
		StateDone:      "TASK_STATE_COMPLETED",
		StateCommitted: "TASK_STATE_COMPLETED",
		StateBlocked:   "TASK_STATE_INPUT_REQUIRED",
		StateCancelled: "TASK_STATE_CANCELED",
		StateFailed:    "TASK_STATE_FAILED",
		"weird":        "TASK_STATE_UNSPECIFIED",
	}
	for in, want := range cases {
		if got := A2AState(in); got != want {
			t.Errorf("A2AState(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestAgentCard(t *testing.T) {
	b, err := json.Marshal(AgentCard("127.0.0.1:9"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	for _, want := range []string{`"name":"lm-coord"`,
		`"version":"0.1.0"`, `"url":"http://127.0.0.1:9/a2a"`,
		`"protocolBinding":"JSONRPC"`, `"protocolVersion":"1.0"`,
		`"streaming":false`, `"pushNotifications":false`,
		`"scheme":"Bearer"`, `"list":[]`, `"id":"board"`} {
		if !strings.Contains(s, want) {
			t.Errorf("card %s lacks %s", s, want)
		}
	}
	if strings.Contains(strings.ToLower(s), "token") {
		t.Errorf("card %s mentions a token", s)
	}
}

// TestErrorCodeValues pins every JSON-RPC and A2A error code to its
// published number, so a sign flip in neg fails (issue #20).
func TestErrorCodeValues(t *testing.T) {
	got := []int{codeParse, codeInvalidRequest, codeNoMethod,
		codeInvalidParams, codeInternal, codeTaskNotFound,
		codeNotCancelable, codeUnsupported, codeVersion,
		rpcParse, rpcInvalidRequest, rpcNoMethod, rpcInvalidParams}
	want := []int{-32700, -32600, -32601, -32602, -32603, -32001,
		-32002, -32004, -32009, -32700, -32600, -32601, -32602}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("code %d = %d, want %d", i, got[i], want[i])
		}
	}
}

// TestDurationValues pins every duration written as a plain literal,
// so a typo in its digits fails (issue #20).
func TestDurationValues(t *testing.T) {
	got := []time.Duration{ClaimLease, CommitLease, TestExtra,
		CoordLease, clientTimeout, firstBackoff, startWait,
		gitTimeout, shutdownWait}
	want := []time.Duration{15 * time.Minute, 15 * time.Minute,
		5 * time.Minute, 20 * time.Minute, 30 * time.Second,
		100 * time.Millisecond, 10 * time.Second, time.Minute,
		5 * time.Second}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("duration %d = %v, want %v", i, got[i], want[i])
		}
	}
}
