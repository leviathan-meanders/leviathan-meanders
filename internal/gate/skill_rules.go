// SPDX-License-Identifier: Apache-2.0
package gate

// The domain trigger table (spec 00 §3.2, REQ-00-133 and REQ-00-027;
// every required skill hard-blocks, REQ-00-112). A reviewer runs
// only when a changed path is in its own domain, so a gate-tool change
// no longer wakes the UI, API, or web-app reviewers. Releases and
// fail-closed changes still run all 52 skills.
// Example: the plumber comes for a leak, not for a new lamp.

// skillRule is one way a path can need a skill. A path matches when it
// is not excluded and any of these holds: it is an exact path or base
// name; it is under a scope and has one of the kinds (no kinds means
// any file; no scopes with kinds means anywhere; code means any
// isCodeFile path, in addition to kinds); or a token matches
// and the path is under a token scope (no token scopes means anywhere).
// exclKinds excludes by suffix or exact base name; exclSegs excludes a
// path when any of its folder names equals one of them.
type skillRule struct {
	skill     string
	scopes    []string
	kinds     []string
	code      bool
	tokens    []string
	tokScopes []string
	exacts    []string
	bases     []string
	excludes  []string
	exclKinds []string
	exclSegs  []string
}

var (
	// codeKinds feeds isCodeFile only; rules say code: true.
	codeKinds = []string{".go", ".rs", ".cu", ".cuh", ".cpp", ".hpp",
		".h", ".c", ".ts", ".tsx", ".js", ".mjs", ".cjs", ".html",
		".css", ".scss", ".php", ".sh", ".sql", ".bzl"}
	logicKinds = []string{".go", ".rs", ".cu", ".cuh", ".cpp", ".hpp",
		".h", ".c", ".ts", ".tsx", ".js", ".mjs", ".cjs", ".php", ".sh"}
	configKinds = []string{".json", ".yml", ".yaml", ".toml"}
	uiKinds     = []string{".ts", ".html", ".css", ".scss", ".xlf"}
	cmsUIKinds  = []string{".php", ".html", ".twig", ".css", ".js",
		".xml"}
	docKinds  = []string{".md", ".adoc", ".txt"}
	testKinds = []string{"_test.go", "_test.rs", ".spec.ts", ".test.ts",
		"test.php"}
	appScopes = []string{"modules/", "engine_rust/", "engine_cuda/",
		"ui/", "wp-plugin/", "xenforo-addon/", "installer/",
		"migrations/", "cmd/"}
	gateToolScopes = []string{"internal/gate/", "cmd/lm-gate/"}
	gateScopes     = []string{"internal/gate/", "cmd/lm-gate/", "scripts/",
		".github/workflows/"}
	notGateTool = []string{"cmd/lm-gate/"}
	lockBases   = []string{"go.sum", "cargo.lock", "pnpm-lock.yaml",
		"package-lock.json", "yarn.lock", "composer.lock",
		"lake-manifest.json"}
	depBases = []string{"go.mod", "go.sum", "go.work", "go.work.sum",
		"cargo.toml", "cargo.lock", "package.json", "pnpm-lock.yaml",
		"package-lock.json", "composer.json", "composer.lock"}
	stateMods = []string{"modules/mod_shell/", "modules/mod_bridge/",
		"modules/mod_telemetry/", "modules/mod_ledger/"}
)

func with(a []string, b ...string) []string {
	return append(append([]string{}, a...), b...)
}

var codeRules = []skillRule{
	{skill: "security-review", scopes: with(appScopes, "contracts/",
		"third_party/"), code: true, kinds: configKinds,
		excludes: notGateTool},
	{skill: "security-review", scopes: []string{"plugins/", "specs/",
		".opencode/", "wp-plugin/", "xenforo-addon/"}},
	{skill: "security-review", scopes: gateScopes,
		exacts: []string{"lefthook.yml", "agents.md", "claude.md",
			"gemini.md"}, bases: depBases},
	{skill: "defect-hunting-review", scopes: appScopes, kinds: logicKinds,
		excludes: notGateTool},
	{skill: "defect-hunting-review", scopes: gateToolScopes,
		kinds: []string{".go"}},
	{skill: "defect-hunting-review", scopes: []string{"scripts/"},
		kinds: []string{".sh"}},
	{skill: "maintainability-review", scopes: appScopes,
		kinds:    with(logicKinds, ".html", ".css", ".scss"),
		excludes: notGateTool},
	{skill: "maintainability-review", scopes: gateToolScopes,
		kinds: []string{".go"}},
	{skill: "maintainability-review", scopes: []string{"scripts/"},
		kinds: []string{".sh"}},
	{skill: "separation-of-concerns", code: true,
		excludes: []string{"third_party/"},
		exclSegs: []string{"testdata"}},
	{skill: "documentation", kinds: docKinds,
		excludes: []string{"third_party/"}},
	{skill: "documentation", scopes: with(appScopes, "contracts/",
		"plugins/"), code: true, excludes: notGateTool,
		exclKinds: testKinds},
	{skill: "documentation", scopes: gateToolScopes,
		kinds: []string{".go"}, exclKinds: testKinds,
		exacts: []string{"scripts/gate.sh", "scripts/tier2.sh",
			"lefthook.yml"}},
	{skill: "documentation", scopes: []string{".github/workflows/"}},
	{skill: "regression-review", scopes: []string{"migrations/",
		"contracts/", "modules/mod_ledger/", "modules/mod_learn/",
		"modules/mod_discover/", "modules/mod_bridge/",
		"modules/mod_corpus/", "modules/mod_graph/",
		"modules/mod_shell/", "installer/", "engine_rust/",
		"wp-plugin/", "xenforo-addon/", "tests/golden",
		"tests/fixtures", "internal/gate/receipt", "internal/gate/cache",
		"scripts/pin-gate.sh"},
		tokens: []string{"golden", "fixture", "baseline", "migrat",
			"schema", "resume", "checkpoint"},
		tokScopes: with(appScopes, gateScopes...)},
	{skill: "regression-review", kinds: []string{".sql"}},
	{skill: "architecture-review", scopes: []string{"modules/",
		"engine_rust/", "engine_cuda/", "migrations/", "contracts/",
		"ui/src/", "docs/adr/"},
		bases: []string{"go.mod", "cargo.toml", ".buckconfig", "buck"}},
	{skill: "resilience-fault-review", scopes: []string{"modules/",
		"installer/", "engine_rust/", "engine_cuda/", "wp-plugin/",
		"xenforo-addon/", "migrations/", "internal/gate/freeze",
		"internal/gate/receipt", "internal/gate/cache",
		"scripts/heavy-"},
		exacts: []string{".github/workflows/cache-prune.yml",
			".github/workflows/heavy.yml"},
		tokens: []string{"retry", "timeout", "backoff", "checkpoint",
			"resume", "queue", "nats", "temporal", "shutdown", "drain"},
		tokScopes: with(appScopes, gateScopes...)},
	{skill: "observability-review", scopes: []string{"modules/",
		"ui/src/", "installer/", "engine_rust/"}, code: true,
		tokens: []string{"log", "metric", "trace", "audit", "alert",
			"progress", "observ"}, tokScopes: appScopes,
		excludes: notGateTool},
	{skill: "policy-guardrail-review", scopes: []string{
		"modules/mod_discover/", "modules/mod_learn/",
		"modules/mod_gate/", "contracts/settings", "contracts/policy"},
		tokens: []string{"weight", "score", "veto", "policy", "flag",
			"setting", "registry", "autotun", "guardrail"},
		tokScopes: []string{"modules/", "engine_rust/"}},
}

var areaRules = []skillRule{
	{skill: "privacy-redaction-review", scopes: with(appScopes,
		"contracts/", "plugins/", "tests/", "specs/", "docs/runbooks/",
		"docs/adr/", ".github/workflows/"), excludes: notGateTool,
		tokens: []string{"deny", "secret", "redact", "privacy",
			"forbidden", "vault"}, exacts: []string{"lefthook.yml"}},
	{skill: "privacy-redaction-review", scopes: gateToolScopes,
		kinds: []string{"_test.go"}},
	{skill: "tdd-review", scopes: with(appScopes, "tests/",
		"plugins/claude-leviathan/hooks/"), code: true,
		kinds: testKinds, excludes: notGateTool},
	{skill: "tdd-review", kinds: testKinds,
		exacts: []string{"scripts/tier2.sh", "scripts/go-shards.sh"}},
	{skill: "qa-review", scopes: []string{"modules/", "ui/src/",
		"installer/", "plugins/", "wp-plugin/",
		"xenforo-addon/", "migrations/", "cmd/"},
		code: true, kinds: configKinds, excludes: notGateTool},
	{skill: "qa-review", scopes: []string{"plugins/"}},
	{skill: "fuzz-parser-review", scopes: []string{"engine_rust/",
		"modules/mod_corpus/", "modules/mod_telemetry/",
		"modules/mod_bridge/", "modules/mod_gate/", "wp-plugin/",
		"xenforo-addon/"}, code: true},
	{skill: "fuzz-parser-review", scopes: []string{"contracts/"},
		kinds: []string{".json"},
		tokens: []string{"fuzz", "parse", "decode", "lexer", "token",
			"sanitize", "extract", "unmarshal", "deserial", "frame",
			"ingest"}, tokScopes: appScopes},
	{skill: "fuzz-parser-review", tokens: []string{"parse", "decode",
		"fuzz", "lexer", "frame", "objects", "index", "untrusted",
		"attr"}, tokScopes: gateToolScopes},
	{skill: "race-conditions-review", scopes: with(stateMods,
		"engine_rust/", "engine_cuda/"), code: true,
		exacts: []string{"scripts/tier2.sh", "scripts/go-shards.sh"},
		tokens: []string{"race", "lock", "mutex", "atomic", "sync",
			"async", "channel", "goroutine", "thread", "stream",
			"parallel", "pool", "worker", "lease", "fence", "concurr",
			"freeze", "shard"}, tokScopes: with(appScopes, gateScopes...),
		exclKinds: lockBases},
	{skill: "concurrency-idempotency-review", scopes: with(stateMods,
		"internal/gate/freeze"),
		code: true, exacts: []string{"scripts/heavy-report.sh",
			".github/workflows/heavy.yml", ".github/workflows/ci.yml"},
		tokens: []string{"retry", "idempot", "queue", "outbox", "inbox",
			"job", "lease", "fence", "dedupe", "nats", "temporal",
			"worker", "txn", "transaction", "cancel"},
		tokScopes: []string{"modules/"}},
}
