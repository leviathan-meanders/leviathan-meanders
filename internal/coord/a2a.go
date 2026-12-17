// SPDX-License-Identifier: Apache-2.0
package coord

import (
	"bytes"
	"encoding/json"
	"strconv"
	"time"
)

// JSON-RPC 2.0 and A2A 1.0 error codes. They are negative; neg keeps
// the minus sign out of package-level values, where coverage never
// reaches it (issue #20).
var (
	codeParse          = neg(32700)
	codeInvalidRequest = neg(32600)
	codeNoMethod       = neg(32601)
	codeInvalidParams  = neg(32602)
	codeInternal       = neg(32603)
	codeTaskNotFound   = neg(32001)
	codeNotCancelable  = neg(32002)
	codeUnsupported    = neg(32004)
	codeVersion        = neg(32009)
)

// neg returns -n.
func neg(n int) int {
	return -n
}

// a2aUnsupported are the A2A methods lm-coord does not offer.
var a2aUnsupported = map[string]bool{
	"SendStreamingMessage":             true,
	"SubscribeToTask":                  true,
	"CreateTaskPushNotificationConfig": true,
	"GetTaskPushNotificationConfig":    true,
	"ListTaskPushNotificationConfig":   true,
	"DeleteTaskPushNotificationConfig": true,
	"GetExtendedAgentCard":             true,
}

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

// rpcFail builds an error answer.
func rpcFail(id json.RawMessage, code int, msg string) rpcResponse {
	return rpcResponse{JSONRPC: "2.0", ID: id,
		Error: &rpcError{Code: code, Message: msg}}
}

// a2a answers one JSON-RPC 2.0 body sent to POST /a2a.
func (h *handler) a2a(version string, body []byte) rpcResponse {
	if !json.Valid(body) {
		return rpcFail(nil, codeParse,
			"parse error: the body is not JSON; fix: send JSON-RPC 2.0")
	}
	var req rpcRequest
	err := json.Unmarshal(body, &req)
	if err != nil || req.JSONRPC != "2.0" || req.Method == "" {
		return rpcFail(req.ID, codeInvalidRequest, "invalid request: "+
			"fix: send one JSON-RPC 2.0 object with a method")
	}
	if version != "1.0" {
		return rpcFail(req.ID, codeVersion, "A2A version not "+
			"supported; fix: send the header A2A-Version: 1.0")
	}
	if a2aUnsupported[req.Method] {
		return rpcFail(req.ID, codeUnsupported, "unsupported "+
			"operation "+req.Method+"; fix: use SendMessage, "+
			"GetTask, ListTasks or CancelTask")
	}
	var res any
	var fail *rpcError
	switch req.Method {
	case "SendMessage":
		res, fail = h.sendMessage(req.Params)
	case "GetTask":
		res, fail = h.getTask(req.Params)
	case "ListTasks":
		res, fail = h.listTasks(req.Params)
	case "CancelTask":
		res, fail = h.cancelTask(req.Params)
	default:
		return rpcFail(req.ID, codeNoMethod, "method not found: "+
			req.Method+"; fix: use SendMessage, GetTask, ListTasks "+
			"or CancelTask")
	}
	if fail != nil {
		return rpcFail(req.ID, fail.Code, fail.Message)
	}
	return rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: res}
}

type a2aMeta struct {
	Agent string `json:"agent"`
}

type a2aPart struct {
	Data json.RawMessage `json:"data"`
}

type a2aSendParams struct {
	Message struct {
		Parts    []a2aPart `json:"parts"`
		Metadata a2aMeta   `json:"metadata"`
	} `json:"message"`
}

type a2aTaskParams struct {
	ID       string  `json:"id"`
	Metadata a2aMeta `json:"metadata"`
}

// badParams is the error for params that do not decode.
func badParams(err error, want string) *rpcError {
	return &rpcError{Code: codeInvalidParams, Message: "invalid " +
		"params: " + err.Error() + "; fix: send " + want}
}

// sendMessage runs the board Request held in the first data part.
func (h *handler) sendMessage(raw json.RawMessage) (any, *rpcError) {
	var p a2aSendParams
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, badParams(err, "{\"message\":{...}}")
	}
	var data json.RawMessage
	for _, part := range p.Message.Parts {
		if d := bytes.TrimSpace(part.Data); len(d) > 0 && d[0] == '{' {
			data = d
			break
		}
	}
	if data == nil {
		return nil, &rpcError{Code: codeInvalidParams, Message: "the " +
			"message has no data part; fix: put the board request " +
			"in parts[0].data"}
	}
	var req Request
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		return nil, badParams(err, "a board request in the data part")
	}
	if req.Agent == "" {
		req.Agent = p.Message.Metadata.Agent
	}
	rep, fail := h.run(req)
	if fail != nil {
		return nil, fail
	}
	n := h.seq.Add(1)
	return map[string]any{"message": map[string]any{
		"messageId": "lm-coord-" + strconv.FormatUint(n, 10),
		"role":      "ROLE_AGENT",
		"parts":     []any{map[string]any{"data": rep}},
	}}, nil
}

// run calls the board; a failed save is an internal error.
func (h *handler) run(req Request) (Reply, *rpcError) {
	rep, err := h.d.Do(req)
	if err != nil {
		return Reply{}, &rpcError{Code: codeInternal,
			Message: "board save failed: " + err.Error()}
	}
	return rep, nil
}

// boardFor returns the board view for agent.
func (h *handler) boardFor(agent string) (*View, *rpcError) {
	rep, fail := h.run(Request{Op: "board", Agent: agent})
	if fail != nil {
		return nil, fail
	}
	if !rep.OK || rep.Board == nil {
		return nil, &rpcError{Code: codeInvalidParams,
			Message: "board refused: " + rep.Error}
	}
	return rep.Board, nil
}

// findTask looks up params.id on the board of params.metadata.agent
// and returns the task and the agent name.
func (h *handler) findTask(raw json.RawMessage) (*Task, string,
	*rpcError) {
	var p a2aTaskParams
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, "", badParams(err, "{\"id\":...,\"metadata\":"+
			"{\"agent\":...}}")
	}
	v, fail := h.boardFor(p.Metadata.Agent)
	if fail != nil {
		return nil, "", fail
	}
	for i := range v.Tasks {
		if v.Tasks[i].ID == p.ID {
			t := v.Tasks[i]
			return &t, p.Metadata.Agent, nil
		}
	}
	return nil, "", &rpcError{Code: codeTaskNotFound, Message: "task " +
		"not found: no task " + p.ID + "; fix: call ListTasks"}
}

// getTask answers GetTask.
func (h *handler) getTask(raw json.RawMessage) (any, *rpcError) {
	t, _, fail := h.findTask(raw)
	if fail != nil {
		return nil, fail
	}
	return h.a2aTask(*t), nil
}

// listTasks answers ListTasks with every board task.
func (h *handler) listTasks(raw json.RawMessage) (any, *rpcError) {
	var p a2aTaskParams
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, badParams(err, "{\"metadata\":{\"agent\":...}}")
	}
	v, fail := h.boardFor(p.Metadata.Agent)
	if fail != nil {
		return nil, fail
	}
	tasks := make([]any, 0, len(v.Tasks))
	for _, t := range v.Tasks {
		tasks = append(tasks, h.a2aTask(t))
	}
	return map[string]any{"tasks": tasks, "nextPageToken": "",
		"pageSize": len(tasks), "totalSize": len(tasks)}, nil
}

// cancelTask answers CancelTask through the board op cancel.
func (h *handler) cancelTask(raw json.RawMessage) (any, *rpcError) {
	t, agent, fail := h.findTask(raw)
	if fail != nil {
		return nil, fail
	}
	rep, fail := h.run(Request{Op: "cancel", Agent: agent, Task: t.ID})
	if fail != nil {
		return nil, fail
	}
	if !rep.OK {
		return nil, &rpcError{Code: codeNotCancelable,
			Message: "task not cancelable: " + rep.Error}
	}
	if rep.Task != nil {
		return h.a2aTask(*rep.Task), nil
	}
	t.State = StateCancelled
	return h.a2aTask(*t), nil
}

// a2aTask renders a board task as an A2A task.
func (h *handler) a2aTask(t Task) map[string]any {
	paths := t.Paths
	if paths == nil {
		paths = []string{}
	}
	return map[string]any{
		"id":        t.ID,
		"contextId": "lm-coord",
		"status": map[string]any{
			"state":     A2AState(t.State),
			"timestamp": h.now().UTC().Format(time.RFC3339),
		},
		"metadata": map[string]any{"title": t.Title,
			"queue": t.Queue, "owner": t.Owner, "paths": paths},
	}
}

// A2AState maps a board state to its A2A 1.0 task state.
func A2AState(boardState string) string {
	switch boardState {
	case StateOpen:
		return "TASK_STATE_SUBMITTED"
	case StateClaimed:
		return "TASK_STATE_WORKING"
	case StateDone, StateCommitted:
		return "TASK_STATE_COMPLETED"
	case StateBlocked:
		return "TASK_STATE_INPUT_REQUIRED"
	case StateCancelled:
		return "TASK_STATE_CANCELED"
	case StateFailed:
		return "TASK_STATE_FAILED"
	}
	return "TASK_STATE_UNSPECIFIED"
}

// AgentCard is the public A2A Agent Card. It holds no secret.
func AgentCard(addr string) map[string]any {
	modes := []string{"application/json"}
	return map[string]any{
		"name": "lm-coord",
		"description": "Local board that keeps coding agents' " +
			"claims and the commit and test locks apart.",
		"version": "0.1.0",
		"supportedInterfaces": []any{map[string]any{
			"url":             "http://" + addr + "/a2a",
			"protocolBinding": "JSONRPC",
			"protocolVersion": "1.0",
		}},
		"capabilities": map[string]any{"streaming": false,
			"pushNotifications": false},
		"defaultInputModes":  modes,
		"defaultOutputModes": modes,
		"skills": []any{map[string]any{
			"id":   "board",
			"name": "board",
			"description": "Register, claim paths, take the commit " +
				"and test locks, and report task progress.",
			"tags": []string{"coordination"},
		}},
		"securitySchemes": map[string]any{"bearer": map[string]any{
			"httpAuthSecurityScheme": map[string]any{
				"scheme": "Bearer"}}},
		"securityRequirements": []any{map[string]any{
			"schemes": map[string]any{"bearer": map[string]any{
				"list": []string{}}}}},
	}
}
