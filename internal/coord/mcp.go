// SPDX-License-Identifier: Apache-2.0
package coord

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// mcpVersion is the MCP protocol version lm-coord prefers.
const mcpVersion = "2025-06-18"

// mcpVersions are the protocol versions lm-coord accepts as asked.
var mcpVersions = []string{"2025-06-18", "2025-03-26", "2024-11-05"}

// JSON-RPC 2.0 error codes used by the MCP front.
var (
	rpcParse          = neg(32700)
	rpcInvalidRequest = neg(32600)
	rpcNoMethod       = neg(32601)
	rpcInvalidParams  = neg(32602)
)

// rpcIn is one incoming JSON-RPC 2.0 message. ID is empty for a
// notification.
type rpcIn struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

// rpcErr is a JSON-RPC 2.0 error object.
type rpcErr struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// rpcOut is one outgoing JSON-RPC 2.0 response.
type rpcOut struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcErr         `json:"error,omitempty"`
}

// ServeMCP runs the MCP server on newline-delimited JSON-RPC 2.0
// messages from in, writing answers to out. Every tool call runs as
// agent; the agent never comes from the tool arguments. It returns
// nil at the end of in.
func ServeMCP(in io.Reader, out io.Writer, d Doer, agent string) error {
	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 0, 64<<10), MaxBody)
	for sc.Scan() {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 {
			continue
		}
		res, ok := handleMCP(line, d, agent)
		if !ok {
			continue
		}
		data, err := marshalJSON(res)
		if err != nil {
			return fmt.Errorf("cannot encode an MCP answer: %v; "+
				"fix: report this as an lm-coord bug", err)
		}
		if _, err := out.Write(append(data, '\n')); err != nil {
			return fmt.Errorf("cannot write an MCP answer: %v; "+
				"fix: restart the agent tool", err)
		}
	}
	if err := sc.Err(); err != nil {
		return fmt.Errorf("cannot read MCP input: %v; fix: keep "+
			"each message under %d bytes", err, MaxBody)
	}
	return nil
}

// handleMCP answers one message. ok is false for a notification.
func handleMCP(line []byte, d Doer, agent string) (rpcOut, bool) {
	var m rpcIn
	if err := json.Unmarshal(line, &m); err != nil {
		return errOut(json.RawMessage("null"), rpcParse,
			"bad JSON: "+err.Error()), true
	}
	if len(m.ID) == 0 {
		return rpcOut{}, false
	}
	if m.JSONRPC != "2.0" || m.Method == "" {
		return errOut(m.ID, rpcInvalidRequest, "not a JSON-RPC 2.0 "+
			"request; send jsonrpc \"2.0\" and a method"), true
	}
	switch m.Method {
	case "initialize":
		return okOut(m.ID, initResult(m.Params)), true
	case "ping":
		return okOut(m.ID, map[string]any{}), true
	case "tools/list":
		return okOut(m.ID, map[string]any{"tools": toolList()}), true
	case "tools/call":
		return callTool(m, d, agent), true
	}
	return errOut(m.ID, rpcNoMethod, "unknown method "+m.Method+
		"; use initialize, ping, tools/list or tools/call"), true
}

// okOut builds a success response.
func okOut(id json.RawMessage, result any) rpcOut {
	return rpcOut{JSONRPC: "2.0", ID: id, Result: result}
}

// errOut builds an error response.
func errOut(id json.RawMessage, code int, msg string) rpcOut {
	return rpcOut{JSONRPC: "2.0", ID: id,
		Error: &rpcErr{Code: code, Message: msg}}
}

// initResult answers initialize, echoing a supported client version.
func initResult(params json.RawMessage) map[string]any {
	var p struct {
		ProtocolVersion string `json:"protocolVersion"`
	}
	ver := mcpVersion
	if json.Unmarshal(params, &p) == nil {
		for _, v := range mcpVersions {
			if p.ProtocolVersion == v {
				ver = v
			}
		}
	}
	return map[string]any{
		"protocolVersion": ver,
		"capabilities":    map[string]any{"tools": map[string]any{}},
		"serverInfo": map[string]any{"name": "lm-coord",
			"version": "0.1.0"},
	}
}

// toolArgs are every argument a coord_ tool may take.
type toolArgs struct {
	Tool  string   `json:"tool"`
	Task  string   `json:"task"`
	Paths []string `json:"paths"`
	Lock  string   `json:"lock"`
	Hard  int      `json:"hard"`
	Text  string   `json:"text"`
	Title string   `json:"title"`
	Queue string   `json:"queue"`
	Tree  string   `json:"tree"`
}

// callTool runs tools/call: one coord_ tool as one board Request.
func callTool(m rpcIn, d Doer, agent string) rpcOut {
	var p struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	if err := json.Unmarshal(m.Params, &p); err != nil {
		return errOut(m.ID, rpcInvalidParams, "bad tools/call "+
			"params: "+err.Error()+"; send name and arguments")
	}
	spec, found := findTool(p.Name)
	if !found {
		return okOut(m.ID, toolText("unknown tool "+p.Name+
			"; use one of "+strings.Join(toolNames(), ", "), true))
	}
	var a toolArgs
	if len(p.Arguments) > 0 && string(p.Arguments) != "null" {
		if err := json.Unmarshal(p.Arguments, &a); err != nil {
			return okOut(m.ID, toolText("bad arguments for "+
				p.Name+": "+err.Error()+"; fix: follow its "+
				"inputSchema", true))
		}
	}
	req := Request{Op: spec.op, Agent: agent, Tool: a.Tool,
		Task: a.Task, Paths: a.Paths, Lock: a.Lock, Hard: a.Hard,
		Text: a.Text, Title: a.Title, Queue: a.Queue, Tree: a.Tree}
	rep, err := d.Do(req)
	if err != nil {
		return okOut(m.ID, toolText(err.Error(), true))
	}
	data, err := marshalJSON(rep)
	if err != nil {
		return okOut(m.ID, toolText("cannot encode the reply: "+
			err.Error(), true))
	}
	return okOut(m.ID, toolText(string(data), !rep.OK))
}

// toolText is a tools/call result with one text item.
func toolText(text string, isErr bool) map[string]any {
	return map[string]any{
		"content": []map[string]any{{"type": "text", "text": text}},
		"isError": isErr,
	}
}

// toolSpec is one coord_ tool: its board op, description and the
// argument names it takes.
type toolSpec struct {
	name, op, desc string
	args, required []string
}

// toolSpecs lists every MCP tool, in the order tools/list shows them.
var toolSpecs = makeToolSpecs()

// makeToolSpecs builds toolSpecs. The text is joined inside a function,
// not in a package-level value, so coverage reaches it (issue #20).
func makeToolSpecs() []toolSpec {
	return []toolSpec{
		{"coord_board", "board", "Show the board: agents, tasks, " +
			"locks, the log, and your share of the CPU cores.",
			nil, nil},
		{"coord_register", "register", "Register yourself with your " +
			"agent tool. Call this first.", []string{"tool"},
			[]string{"tool"}},
		{"coord_claim", "claim", "Claim an open task and the files or " +
			"folders (ending in /) you will edit; for your own blocked " +
			"task, leave out paths to keep its paths.",
			[]string{"task", "paths"}, []string{"task"}},
		{"coord_take", "take", "Take over a done task from another " +
			"agent to commit it, or a blocked task (coordinator only).",
			[]string{"task"}, []string{"task"}},
		{"coord_heartbeat", "heartbeat", "Say you are still working; " +
			"renews your task and lock leases.", nil, nil},
		{"coord_lock", "lock", "Take the commit lock, or the test " +
			"lock with the run's hard limit in seconds.",
			[]string{"lock", "hard"}, []string{"lock"}},
		{"coord_unlock", "unlock", "Free a lock you hold.",
			[]string{"lock"}, []string{"lock"}},
		{"coord_done", "done", "Mark your claimed task done and " +
			"waiting for the commit, with an optional note. Give the " +
			"staged tree that scripts/tier2.sh passed in full.",
			[]string{"task", "text", "tree"}, []string{"task", "tree"}},
		{"coord_release", "release", "Mark your task committed and " +
			"free its paths.", []string{"task"}, []string{"task"}},
		{"coord_note", "note", "Add a note to a task, or to the " +
			"board log when task is empty.",
			[]string{"task", "text"}, []string{"text"}},
		{"coord_block", "block", "Mark your task blocked because it " +
			"needs the owner, and say why.",
			[]string{"task", "text"}, []string{"task", "text"}},
		{"coord_fail", "fail", "Mark your task failed, and say why.",
			[]string{"task", "text"}, []string{"task", "text"}},
		{"coord_cancel", "cancel", "Cancel a task you own (the " +
			"coordinator may cancel any task).", []string{"task"},
			[]string{"task"}},
		{"coord_add", "add", "Coordinator only: add a task from the " +
			"agreed queue to the board.", []string{"title", "queue"},
			[]string{"title"}},
	}
}

// argSchemas are the JSON Schemas of every tool argument.
var argSchemas = makeArgSchemas()

// makeArgSchemas builds argSchemas inside a function (issue #20).
func makeArgSchemas() map[string]map[string]any {
	return map[string]map[string]any{
		"tool": {"type": "string", "enum": Tools,
			"description": "Your agent tool."},
		"task": {"type": "string",
			"description": "The task id, such as T3."},
		"paths": {"type": "array", "minItems": 1, "maxItems": MaxPaths,
			"items": map[string]any{"type": "string",
				"maxLength": MaxPathLen},
			"description": "Repository paths with / separators; a " +
				"folder ends in /."},
		"lock": {"type": "string",
			"enum":        []string{LockCommit, LockTest},
			"description": "The lock name."},
		"hard": {"type": "integer", "minimum": 1, "maximum": maxHard,
			"description": "The test run's hard limit in seconds " +
				"(test lock only)."},
		"text": {"type": "string", "maxLength": MaxNote,
			"description": "Plain-English text."},
		"title": {"type": "string", "maxLength": maxTitle,
			"description": "The task title."},
		"tree": {"type": "string", "pattern": "^[0-9a-f]{64}$",
			"description": "The staged tree hash (git write-tree) " +
				"that scripts/tier2.sh passed."},
		"queue": {"type": "string", "maxLength": maxQueue,
			"description": "The queue item the task belongs to."},
	}
}

// findTool returns the spec named name.
func findTool(name string) (toolSpec, bool) {
	for _, s := range toolSpecs {
		if s.name == name {
			return s, true
		}
	}
	return toolSpec{}, false
}

// toolNames lists the tool names in order.
func toolNames() []string {
	names := make([]string, 0, len(toolSpecs))
	for _, s := range toolSpecs {
		names = append(names, s.name)
	}
	return names
}

// toolList builds the tools/list result.
func toolList() []map[string]any {
	list := make([]map[string]any, 0, len(toolSpecs))
	for _, s := range toolSpecs {
		props := map[string]any{}
		for _, a := range s.args {
			props[a] = argSchemas[a]
		}
		schema := map[string]any{"type": "object",
			"properties": props, "additionalProperties": false}
		if len(s.required) > 0 {
			schema["required"] = s.required
		}
		list = append(list, map[string]any{"name": s.name,
			"description": s.desc, "inputSchema": schema})
	}
	return list
}
