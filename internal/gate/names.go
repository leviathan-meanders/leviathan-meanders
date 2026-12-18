// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"path"
	"strings"
	"time"
)

const (
	maxCodeBytes    = 5000000
	maxDocBytes     = 50000000
	maxLoadBytes    = 128000000
	maxFullBytes    = 512000000
	maxIndexEntries = 5000
	maxTreeEntries  = 100000

	// waitDelay bounds how long a cancelled command may hold its
	// output pipe open through a grandchild (for example a Git helper).
	waitDelay time.Duration = 5_000_000_000 // 5 seconds

	// MaxScanBytes caps text piped to the scan command.
	MaxScanBytes    = maxDocBytes
	maxCacheBytes   = 4000000000
	maxCacheEntries = 200000
)

var allowedExt = map[string]bool{
	"go": true, "rs": true, "bzl": true, "cpp": true, "cc": true,
	"cxx": true, "h": true, "hpp": true, "cu": true, "cuh": true,
	"ts": true, "tsx": true, "html": true, "css": true,
	"scss": true, "sh": true, "bash": true, "php": true,
	"sql":  true,
	"json": true, "yml": true, "yaml": true, "toml": true,
	"ini": true, "conf": true, "md": true, "txt": true,
	"map": true,
	"png": true, "jpg": true, "jpeg": true, "gif": true,
	"ico": true, "svg": true, "woff": true, "woff2": true,
	"ttf": true, "otf": true, "webp": true, "webmanifest": true,
	"pdf": true,
}

var allowedBase = map[string]bool{
	"license": true, "notice": true,
	"go.mod": true, "go.sum": true,
	".gitignore": true, ".gitattributes": true, ".editorconfig": true,
	"codeowners": true, ".mailmap": true, ".git-blame-ignore-revs": true,
	"cargo.lock": true, "buck": true, ".buckconfig": true,
	".buckroot": true,
}

var bannedExt = map[string]bool{
	"ps1": true, "psm1": true, "psd1": true,
	"py": true, "pyw": true, "java": true, "class": true,
	"jar": true, "gradle": true, "kts": true, "bat": true,
	"cmd": true, "rb": true, "kt": true,
	"ipynb": true, "phtml": true, "phar": true, "cs": true,
	"csproj": true, "sln": true, "swift": true, "lua": true,
	"pl": true, "r": true, "scala": true, "groovy": true,
	"dart": true, "jsp": true, "php5": true, "pht": true,
	"phps": true, "onnx": true, "gguf": true, "dll": true,
	"exe": true, "so": true, "a": true, "lib": true, "zip": true,
	"pem": true, "key": true, "p12": true, "kdbx": true,
	"pfx": true, "jks": true, "keystore": true, "ppk": true,
	"asc": true, "gpg": true, "ovpn": true, "js": true,
	"jsx": true, "mjs": true, "cjs": true,
}

var bannedBase = map[string]bool{
	"dockerfile": true, "containerfile": true,
	".env": true, "id_rsa": true, "id_ed25519": true,
	"id_ecdsa": true, "id_dsa": true, ".netrc": true,
	".htpasswd": true, ".git-credentials": true, ".npmrc": true,
	".pypirc": true, ".s3cfg": true, "gate.key": true,
	"requirements.txt": true, "pyproject.toml": true,
	"tox.ini": true, "setup.cfg": true, "pipfile": true,
	"pipfile.lock": true, "poetry.lock": true,
	"environment.yml": true,
	// Buck2 is the one build graph (ADR-0002): no Make or CMake.
	"makefile": true, "gnumakefile": true, "cmakelists.txt": true,
	"build.ninja": true,
}

var sourceExt = map[string]bool{
	"go": true, "rs": true, "bzl": true, "cpp": true, "cc": true,
	"cxx": true,
	"h":   true, "hpp": true, "cu": true, "cuh": true,
	"ts": true, "tsx": true, "html": true, "css": true,
	"scss": true, "sh": true, "bash": true, "php": true,
	"sql": true,
	// Lean proofs, Starlark, and C count as code too (spec 00 §3.2,
	// REQ-00-165); C stays refused by allowedExt.
	"lean": true, "star": true, "c": true,
}

// sourceBase names extensionless source files: BUCK is Starlark.
var sourceBase = map[string]bool{"buck": true}

// configBase names extensionless config files. Cargo.lock is not
// here: it is generated, so geometry does not apply to it.
var configBase = map[string]bool{".buckconfig": true, ".buckroot": true}

var configExt = map[string]bool{
	"json": true, "yml": true, "yaml": true, "toml": true,
	"ini": true, "conf": true,
}

var binaryExt = map[string]bool{
	"png": true, "jpg": true, "jpeg": true, "gif": true,
	"ico": true, "woff": true, "woff2": true, "ttf": true,
	"otf": true, "webp": true, "pdf": true, "onnx": true,
	"gguf": true, "dll": true, "exe": true, "so": true,
	"a": true, "lib": true, "zip": true, "jar": true, "class": true,
}

var assetExt = map[string]bool{
	"png": true, "jpg": true, "jpeg": true, "gif": true,
	"ico": true, "svg": true, "woff": true, "woff2": true,
	"ttf": true, "otf": true, "webp": true, "pdf": true,
}

var reservedBase = map[string]bool{
	"con": true, "prn": true, "aux": true, "nul": true,
	"com1": true, "com2": true, "com3": true, "com4": true,
	"com5": true, "com6": true, "com7": true, "com8": true,
	"com9": true, "lpt1": true, "lpt2": true, "lpt3": true,
	"lpt4": true, "lpt5": true, "lpt6": true, "lpt7": true,
	"lpt8": true, "lpt9": true,
}

func extOf(p string) string {
	return strings.TrimPrefix(strings.ToLower(path.Ext(p)), ".")
}

func baseOf(p string) string {
	return strings.ToLower(path.Base(p))
}

// IsDoc reports a Markdown document.
func IsDoc(p string) bool {
	return strings.HasSuffix(strings.ToLower(p), ".md")
}

// IsShell reports a Bash script: a .sh or .bash file, including
// scripts/hooks/*.sh run by lefthook.yml (ADR-0005).
func IsShell(p string) bool {
	ext := extOf(p)
	return ext == "sh" || ext == "bash"
}

// isWorkflowPath reports a tracked GitHub workflow YAML file under
// .github/workflows/, case ignored.
func isWorkflowPath(p string) bool {
	low := strings.ToLower(p)
	return strings.HasPrefix(low, ".github/workflows/") &&
		(strings.HasSuffix(low, ".yml") ||
			strings.HasSuffix(low, ".yaml"))
}

// IsSource reports a source file.
func IsSource(p string) bool {
	return sourceExt[extOf(p)] || sourceBase[baseOf(p)]
}

// IsConfig reports a config file by extension or by base name.
func IsConfig(p string) bool {
	return configExt[extOf(p)] || configBase[baseOf(p)]
}

// IsGeometry reports a file under the size rules.
func IsGeometry(p string) bool {
	if IsDoc(p) || IsAsset(p) {
		return false
	}
	b := baseOf(p)
	if b == "go.mod" || b == ".gitignore" ||
		b == ".gitattributes" || b == ".editorconfig" {
		return true
	}
	return IsSource(p) || IsConfig(p)
}

// IsAsset reports a binary or text asset with the doc size cap.
func IsAsset(p string) bool {
	return assetExt[extOf(p)]
}

// IsBinaryPath reports a known binary asset.
func IsBinaryPath(p string) bool {
	return binaryExt[extOf(p)]
}

// IsText reports a file that can be scanned as text.
func IsText(p string) bool {
	return !IsBinaryPath(p)
}

func sizeLimit(p string) int64 {
	if IsDoc(p) || IsAsset(p) {
		return maxDocBytes
	}
	return maxCodeBytes
}

// IsRuleDoc reports a Markdown document allowed to name banned tools.
func IsRuleDoc(p string) bool {
	if !strings.HasSuffix(strings.ToLower(p), ".md") {
		return false
	}
	switch p {
	case "AGENTS.md", "CLAUDE.md", "GEMINI.md",
		"specs/00-gates.md", "docs/spec-rewrite-plan.md":
		return true
	}
	return strings.HasPrefix(p, ".opencode/skills/")
}

// cat joins text pieces. Long fixed text is split over lines with cat
// instead of +, so mutation testing has no operator to flip in a
// declaration that coverage cannot see (E-142, TC-228).
func cat(parts ...string) string {
	return strings.Join(parts, "")
}

// isHex64 reports a 64-character lower-case hexadecimal string.
func isHex64(s string) bool {
	if len(s) != 64 {
		return false
	}
	for i := range len(s) {
		c := s[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}
