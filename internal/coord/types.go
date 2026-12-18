// SPDX-License-Identifier: Apache-2.0

// Package coord is the local agent coordination server lm-coord
// (spec 00 §3.14). Several coding agents, each in its own clone,
// share one board; it keeps their claims and the commit and test
// locks apart.
// It is a development tool and never ships.
package coord

import (
	"sync"
	"time"
)

// Board task states (spec 00 §3.14).
const (
	StateOpen      = "open"
	StateClaimed   = "claimed"
	StateDone      = "done"
	StateCommitted = "committed"
	StateBlocked   = "blocked"
	StateCancelled = "cancelled"
	StateFailed    = "failed"
)

// Lock names.
const (
	LockCommit = "commit"
	LockTest   = "test"
)

// Limits (REQ-00-137 and REQ-00-138 own them).
const (
	MaxBody    = 1 << 20
	MaxNote    = 8 << 10
	MaxPaths   = 64
	MaxTasks   = 256
	MaxAgents  = 32
	MaxPathLen = 512
	MaxLog     = 200
	// MaxFinished is how many finished (committed, cancelled or
	// failed) tasks the board keeps, the newest by ID. MaxTasks caps
	// only unfinished tasks (open, claimed, done or blocked).
	MaxFinished = 64
	// MaxTaskNoteBytes and MaxLogBytes cap the total note text a
	// task and the board log keep (the newest notes win).
	MaxTaskNoteBytes = 16 << 10
	MaxLogBytes      = 256 << 10
	ClaimLease       = time.Duration(900_000_000_000) // 15 min
	CommitLease      = time.Duration(900_000_000_000) // 15 min
	TestExtra        = time.Duration(300_000_000_000) // 5 min
	DefaultAddr      = "127.0.0.1:7790"
	// CoordLease is how long a silent coordinator keeps the lead
	// before the next live name in the order takes over.
	CoordLease = time.Duration(1_200_000_000_000) // 20 min
)

// DefaultCoordinators is the default coordinator order: the first
// live name leads.
const DefaultCoordinators = "claude,opencode,codex,gemini,deepseek"

// Tools are the agent tools an agent may register as.
var Tools = []string{"claude", "opencode", "gemini", "codex",
	"deepseek", "other"}

// Protected are the paths only the coordinator may claim: the
// rulebook-protected paths (CLAUDE.md section 14) plus
// internal/coord/ and cmd/lm-coord/ (so no worker edits the lock
// server without the owner's yes). A name ending in "/" is a folder.
var Protected = []string{"CLAUDE.md", "AGENTS.md", "GEMINI.md",
	"lefthook.yml", "scripts/hooks/", "scripts/gate.sh",
	"internal/gate/", "cmd/lm-gate/", "internal/coord/",
	"cmd/lm-coord/", ".opencode/skills/", ".github/workflows/",
	"plugins/claude-leviathan/hooks/",
	"plugins/claude-leviathan/skills/checks/"}

// Agent is one registered coding agent. Coordinator is set only in a
// View: true for the acting coordinator (see View.Coordinator).
type Agent struct {
	Name        string    `json:"name"`
	Tool        string    `json:"tool"`
	Coordinator bool      `json:"coordinator"`
	Seen        time.Time `json:"seen"`
}

// Note is one line of untrusted text from an agent, or a server
// event such as an expired lease (Agent is then "lm-coord").
type Note struct {
	Agent string    `json:"agent"`
	At    time.Time `json:"at"`
	Text  string    `json:"text"`
}

// Task is one board ticket.
type Task struct {
	ID    string    `json:"id"`
	Title string    `json:"title"`
	Queue string    `json:"queue"`
	State string    `json:"state"`
	Owner string    `json:"owner,omitempty"`
	Paths []string  `json:"paths,omitempty"`
	Lease time.Time `json:"lease,omitempty"`
	Notes []Note    `json:"notes,omitempty"`
}

// Lock is a held lease on the commit or the test lock. Dur is the
// length a heartbeat renews it by.
type Lock struct {
	Holder string        `json:"holder"`
	Lease  time.Time     `json:"lease"`
	Dur    time.Duration `json:"dur"`
}

// State is everything the board persists in state.json.
type State struct {
	Agents map[string]*Agent `json:"agents"`
	Tasks  []*Task           `json:"tasks"`
	Locks  map[string]*Lock  `json:"locks"`
	Log    []Note            `json:"log,omitempty"`
	NextID int               `json:"next_id"`
}

// Request is one board operation, the same for the A2A and MCP
// fronts. Op is one of: board, register, add, claim, take,
// heartbeat, lock, unlock, release, done, note, block, cancel, fail.
// Hard is the test run's watch-run hard limit in seconds (lock test).
type Request struct {
	Op    string   `json:"op"`
	Agent string   `json:"agent"`
	Tool  string   `json:"tool,omitempty"`
	Task  string   `json:"task,omitempty"`
	Title string   `json:"title,omitempty"`
	Queue string   `json:"queue,omitempty"`
	Text  string   `json:"text,omitempty"`
	Lock  string   `json:"lock,omitempty"`
	Paths []string `json:"paths,omitempty"`
	Hard  int      `json:"hard,omitempty"`
	Tree  string   `json:"tree,omitempty"`
}

// View is a read-only copy of the board for one agent. Coordinator
// is the acting coordinator: the first name in the order seen within
// CoordLease, or empty when none is live.
type View struct {
	Agents      []Agent         `json:"agents"`
	Tasks       []Task          `json:"tasks"`
	Locks       map[string]Lock `json:"locks"`
	Log         []Note          `json:"log,omitempty"`
	CoreShare   int             `json:"core_share"`
	Coordinator string          `json:"coordinator,omitempty"`
}

// Reply is the answer to a Request. Error is plain English when OK is
// false. Board is set for op "board"; Task for ops on one task.
type Reply struct {
	OK    bool   `json:"ok"`
	Error string `json:"error,omitempty"`
	Board *View  `json:"board,omitempty"`
	Task  *Task  `json:"task,omitempty"`
}

// Doer runs one Request. *Board and *Client both satisfy it.
type Doer interface {
	Do(req Request) (Reply, error)
}

// GitRunner runs git with args in root and returns its stdout.
type GitRunner func(root string, args ...string) ([]byte, error)

// Board is the in-memory board. All fields are guarded by mu. save
// is called with a copy of the state after every change; now is the
// clock (injected for tests); cores is the machine's core count.
// order is the coordinator order; acting is the last acting
// coordinator seen (empty when none is live), kept to log changes.
type Board struct {
	mu     sync.Mutex
	st     State
	order  []string
	acting string
	cores  int
	now    func() time.Time
	save   func(State) error
	proof  func(tree string) error
}

// Contract of the functions other files provide (one owner each):
//
// board.go:
//   func NewBoard(st State, coordinator string, cores int,
//       now func() time.Time, save func(State) error) *Board
//   func (b *Board) Do(req Request) (Reply, error)
//       error only for a failed save; a refused op is Reply{OK:false}.
//   func (b *Board) Snapshot(agent string) View
// paths.go:
//   func CleanPath(p string) (string, error)
//   func Overlaps(a, b string) bool
//   func IsProtected(p string) bool
// store.go:
//   func LoadState(path string) (State, error)  // missing file: empty
//   func SaveState(path string, st State) error // temp file + rename
// token.go:
//   func LoadOrCreateToken(path string) (string, error)
//   func TokenEqual(a, b string) bool
// http.go:
//   func NewHandler(d Doer, token, addr string) http.Handler
//   func CheckLoopback(addr string) error
//   func Serve(ctx context.Context, addr string, h http.Handler) error
// a2a.go:
//   func AgentCard(addr string) map[string]any
//   func A2AState(boardState string) string
// client.go:
//   type Client struct{ Addr, Token string; HTTP *http.Client;
//       Reload func() (string, error); Start func() error;
//       RetryFor time.Duration }
//   func (c *Client) Do(req Request) (Reply, error)
// mcp.go:
//   func ServeMCP(in io.Reader, out io.Writer, d Doer,
//       agent string) error
// verify.go:
//   func VerifyStaged(root, agent string, v View, git GitRunner) error
//   func DefaultGit(root string, args ...string) ([]byte, error)
// proof.go:
//   func (b *Board) SetTestProof(proof func(tree string) error)
