// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"slices"
	"strings"
)

type numberedLine struct {
	num  int
	text string
}

type rawLogical struct {
	num              int
	text             string
	blank, stepStart bool
}

type dlStanza struct {
	lines []numberedLine
	vars  []string
}

var pinnedADRPairs = strings.Fields(cat(
	"buck2-x86_64-pc-windows-msvc.exe.zst ",
	"a7d8010ba158a396cdf76ab7b6cbd4d89ff3bca99f753c9d3760d0129dac1423 ",
	"buck2-x86_64-unknown-linux-gnu.zst ",
	"bee8117b790b6bf39f6c94ae2c4e3a1105db940c2fd4ede2e8624b34acb0d8e8 ",
	"lefthook_2.3.2_Windows_x86_64.exe ",
	"8d32b83d93abf30d89de7d45151ab4311cf97c187d7e7db8ddec9549d4517558 ",
	"lefthook_2.3.2_Linux_x86_64 ",
	"1e3fa8e82f7088a3a80811d32c2aeab3867b010c0fc184ef29cea8973a2caab4 ",
	"goreleaser_Windows_x86_64.zip ",
	"0fc5d2d9b4d4fb28c624a6f3b046b56c452506338ba2db5f616ce839994c9fb8 ",
	"goreleaser_Linux_x86_64.tar.gz ",
	"ec0820f23721d75a7ab89286ef21d5bcc4693c499c8a4e2872de34bc7289fa7f"))

var pinnedBuildTools = strings.Fields(
	cat("buck2 reindeer lefthook goreleaser rustup elan lean kani cbmc ",
		"clang-tidy clang-format cargo-deny cargo-audit cargo-fuzz ",
		"cargo-mutants cuda nvcc compute-sanitizer"))

var bazelDaggerBases = wordSet(cat("workspace workspace.bazel module.bazel ",
	"build.bazel build .bazelrc .bazelversion .bazelignore ",
	"dagger.json dagger.cue"))

var buck2RemoteIdents = strings.Fields(
	cat("buck2_re_client remote_execution re_address cas_address ",
		"action_cache_address use_remote_execution remote_cache http_cache"))

var yamlStepKeys = wordSet(cat("name uses run id if env with shell ",
	"working-directory continue-on-error timeout-minutes script group"))

var yamlExtraMeta = wordSet(cat("steps jobs on permissions runs-on needs ",
	"strategy matrix"))

// CheckBuildTools enforces REQ-00-088, REQ-00-089, REQ-00-093, and
// ADR-0006 across Bazel, Dagger, Buck2, Lefthook, GoReleaser, and
// pinned build-tool downloads.
func CheckBuildTools(idx *Index, r *Report) {
	if idx == nil {
		return
	}
	for _, e := range idx.Entries {
		if !e.Deleted {
			checkBuildToolEntry(e, r)
		}
	}
}

func checkBuildToolEntry(e Entry, r *Report) {
	low, base, ext := strings.ToLower(e.Path), baseOf(e.Path), extOf(e.Path)
	if bazelDaggerBases[base] || ext == "bazel" || low == ".dagger" ||
		strings.HasPrefix(low, ".dagger/") || strings.Contains(low, "/.dagger/") {
		r.Fail(e.Path, 0, "Bazel and Dagger banned (REQ-00-089)", "rm")
		return
	}
	body, nb := string(e.Content), strings.TrimPrefix(base, ".")
	dl := ext == "sh" || ext == "bash" || ext == "bzl" ||
		((strings.HasPrefix(low, ".github/workflows/") ||
			strings.HasPrefix(low, ".github/actions/")) &&
			(ext == "yml" || ext == "yaml"))
	switch nb {
	case "lefthook-local.yml", "lefthook-local.yaml",
		"lefthook-local.toml", "lefthook-local.json":
		r.Fail(e.Path, 0, "tracked lefthook override (REQ-00-093)", "rm")
		return
	case "lefthook.yml", "lefthook.yaml", "lefthook.toml", "lefthook.json":
		checkLefthookConfig(e.Path, body, r)
		dl = true
	case "goreleaser.yml", "goreleaser.yaml":
		if strings.HasPrefix(base, ".") || low == base {
			checkGoReleaserConfig(e.Path, body, r)
		}
	case "buck":
		dl = true
	}
	if base == ".buckconfig" || base == ".buckconfig.local" ||
		base == "buck" || ext == "bzl" {
		checkBuck2LocalOnly(e.Path, body, r)
	}
	if dl {
		checkLefthookEnvBypass(e.Path, body, r)
		checkToolDownloads(e.Path, body, ext == "yml" || ext == "yaml", r)
	}
}

func checkLefthookEnvBypass(p, body string, r *Report) {
	ex := cat("lef", "thook_exclude")
	for n, raw := range strings.Split(body, "\n") {
		code, msg := stripYAMLComment(strings.TrimSuffix(raw, "\r")), ""
		if slices.Contains(envVarValues(code, "lefthook"), "0") {
			msg = cat("LEFT", "HOOK=0 bypasses hooks (REQ-00-093)")
		} else if slices.ContainsFunc(envVarValues(code, ex),
			func(v string) bool { return v != "" }) {
			msg = cat("LEFT", "HOOK_EXCLUDE skips hooks (REQ-00-093)")
		}
		if msg != "" {
			r.Fail(p, n+1, msg, "rm")
			return
		}
	}
}

type dlFlags struct {
	verify, rustup0, elan0 bool
	hexes                  map[string]bool
}

func collectDLFlags(lines []numberedLine) dlFlags {
	f := dlFlags{hexes: map[string]bool{}}
	for _, ln := range lines {
		low := strings.ToLower(ln.text)
		norm := strings.Join(strings.Fields(low), " ")
		f.verify = f.verify || hasBounded(norm, "sha256sum", isNameByte) ||
			strings.Contains(norm, "shasum -a 256") ||
			strings.Contains(norm, "shasum -a256")
		for w := range strings.FieldsFuncSeq(low, notNameRune) {
			if len(w) == 64 && strings.Trim(w, "0123456789abcdef") == "" {
				f.hexes[w] = true
			}
		}
		f.rustup0 = f.rustup0 ||
			slices.Contains(envVarValues(ln.text, "rustup_auto_install"), "0")
		f.elan0 = f.elan0 ||
			slices.Contains(envVarValues(ln.text, "elan_auto_install"), "0")
	}
	return f
}

// notNameRune splits text into isNameByte words; a rune wider than a
// byte changes when cut to one, so it is never a name byte.
func notNameRune(r rune) bool {
	return rune(byte(r)) != r || !isNameByte(byte(r))
}

func checkToolDownloads(p, body string, isYAML bool, r *Report) {
	for _, st := range splitStanzas(body, isYAML) {
		f, ctx := collectDLFlags(st.lines), stanzaMatch(st, "")
		for _, ln := range st.lines {
			if !checkStanzaLine(p, ln, st, f, ctx, r) {
				return
			}
		}
	}
}

func checkStanzaLine(p string, ln numberedLine, st dlStanza, f dlFlags,
	ctxTool string, r *Report) bool {
	low, explicit := strings.ToLower(ln.text), f.verify && len(f.hexes) > 0
	norm := strings.Join(strings.Fields(low), " ")
	cmdDL := hasBounded(low, "curl", isNameByte) ||
		hasBounded(low, "wget", isNameByte) ||
		strings.Contains(low, "invoke-webrequest") ||
		hasGHDownload(norm)
	urlDL := strings.Contains(low, "https://") &&
		!strings.Contains(low, "actions/") &&
		!strings.Contains(low, "api.github.com")
	if cmdDL || urlDL {
		hasVar := cmdDL && hasVarRef(ln.text)
		if !checkADRAssets(p, ln, st, f, hasVar, r) {
			return false
		}
		tool := linePinnedTool(low)
		if tool == "" && hasVar {
			tool = ctxTool
		}
		if tool != "" && !explicit {
			r.Fail(p, ln.num, "unpinned "+tool+" (REQ-00-088)", "verify sha256")
			return false
		}
	}
	for _, n := range []string{"rustup", "elan"} {
		auto := (n == "rustup" && f.rustup0) || (n == "elan" && f.elan0)
		if (strings.Contains(norm, n+" toolchain install") ||
			hasBounded(norm, n+"-init", isASCIILetter)) &&
			!auto && !explicit {
			r.Fail(p, ln.num, "unpinned "+n+" (REQ-00-088)", "AUTO_INSTALL=0")
			return false
		}
	}
	return true
}

func checkADRAssets(p string, ln numberedLine, st dlStanza, f dlFlags,
	varDL bool, r *Report) bool {
	low := strings.ToLower(ln.text)
	for i := range len(pinnedADRPairs) / 2 {
		a, sha := pinnedADRPairs[2*i], pinnedADRPairs[2*i+1]
		la := strings.ToLower(a)
		hit := strings.Contains(low, la) || (varDL && stanzaMatch(st, la) != "")
		if hit && (!f.verify || !f.hexes[sha]) {
			r.Fail(p, ln.num, a+" lacks SHA-256 (REQ-00-088)", "verify "+sha)
			return false
		}
	}
	return true
}

func linePinnedTool(low string) string {
	for _, tool := range pinnedBuildTools {
		if hasBounded(low, tool, isASCIILetter) {
			return tool
		}
	}
	return ""
}

func stanzaMatch(st dlStanza, needle string) string {
	for i := range len(st.lines) + len(st.vars) {
		s := ""
		if i < len(st.lines) {
			s = st.lines[i].text
		} else {
			s = st.vars[i-len(st.lines)]
		}
		low := strings.ToLower(s)
		if needle == "" {
			if t := linePinnedTool(low); t != "" {
				return t
			}
		} else if strings.Contains(low, needle) {
			return needle
		}
	}
	return ""
}

func splitStanzas(body string, isYAML bool) []dlStanza {
	raw := collectLogicalLines(body, isYAML)
	if !isYAML {
		return groupBlankStanzas(raw, false)
	}
	out, start := []dlStanza(nil), 0
	for i, rl := range raw {
		if rl.stepStart && i > start {
			out = append(out, groupBlankStanzas(raw[start:i], true)...)
			start = i
		}
	}
	return append(out, groupBlankStanzas(raw[start:], true)...)
}

func collectLogicalLines(body string, isYAML bool) []rawLogical {
	out, start := []rawLogical(nil), 0
	var cur strings.Builder
	for i, raw := range strings.Split(body, "\n") {
		line := strings.TrimSuffix(raw, "\r")
		blank := strings.TrimSpace(line) == ""
		code := stripYAMLComment(line)
		if !blank && cur.Len() == 0 && strings.TrimSpace(code) == "" {
			continue
		}
		if !blank && cur.Len() == 0 {
			start = i + 1
		}
		if !blank && strings.HasSuffix(code, "\\") &&
			!strings.HasSuffix(code, "\\\\") {
			cur.WriteString(strings.TrimSuffix(code, "\\") + " ")
			continue
		}
		if cur.Len() > 0 || !blank {
			s := cur.String()
			if !blank {
				s += code
			}
			cur.Reset()
			out = append(out, rawLogical{start, s, false,
				isYAML && isYAMLStepStart(s)})
		}
		if blank {
			out = append(out, rawLogical{num: i + 1, blank: true})
		}
	}
	if cur.Len() > 0 {
		s := cur.String()
		out = append(out, rawLogical{start, s, false,
			isYAML && isYAMLStepStart(s)})
	}
	return out
}

func groupBlankStanzas(lines []rawLogical, isYAML bool) []dlStanza {
	out, vars, cur := []dlStanza(nil), []string(nil), []numberedLine(nil)
	for _, rl := range lines {
		if !rl.blank && isVarDefLine(rl.text, isYAML) {
			vars = append(vars, rl.text)
		}
	}
	for _, rl := range lines {
		if !rl.blank {
			cur = append(cur, numberedLine{rl.num, rl.text})
		} else if len(cur) > 0 {
			out, cur = append(out, dlStanza{cur, vars}), nil
		}
	}
	if len(cur) > 0 {
		out = append(out, dlStanza{cur, vars})
	}
	return out
}

func isYAMLStepStart(code string) bool {
	trim := strings.TrimSpace(code)
	if trim == "-" {
		return true
	}
	if !strings.HasPrefix(trim, "- ") && !strings.HasPrefix(trim, "-\t") {
		return false
	}
	rest := strings.TrimSpace(trim[1:])
	col := strings.IndexByte(rest, ':')
	return col > 0 && (col+1 >= len(rest) || rest[col+1] != ':') &&
		yamlStepKeys[strings.ToLower(unquoteYAML(rest[:col]))]
}

func isVarDefLine(line string, isYAML bool) bool {
	t := strings.TrimSpace(line)
	for _, pre := range []string{"export ", "readonly ", "local ",
		"declare "} {
		if rest, ok := strings.CutPrefix(t, pre); ok {
			t = strings.TrimSpace(rest)
			break
		}
	}
	if eq := strings.IndexByte(t, '='); eq > 0 &&
		(eq+1 >= len(t) || t[eq+1] != '=') {
		return isPlainName(strings.TrimSpace(t[:eq]))
	}
	col := strings.IndexByte(t, ':')
	if !isYAML || strings.HasPrefix(t, "-") || col <= 0 ||
		(col+1 < len(t) && t[col+1] == ':') {
		return false
	}
	lhs := strings.TrimSpace(t[:col])
	low := strings.ToLower(lhs)
	return isPlainName(lhs) && !yamlStepKeys[low] && !yamlExtraMeta[low]
}

func hasVarRef(line string) bool {
	for i := range len(line) - 1 {
		if line[i] == '$' && (line[i+1] == '{' || isNameByte(line[i+1])) {
			return true
		}
	}
	return false
}

func envVarValues(code, name string) []string {
	low, vals, next := strings.ToLower(code), []string(nil), 0
	for at := range len(low) {
		if at < next || !strings.HasPrefix(low[at:], name) {
			continue
		}
		end := at + len(name)
		next = end
		if at > 0 && (isNameByte(low[at-1]) || ((low[at-1] == '"' ||
			low[at-1] == '\'') && at >= 2 && isNameByte(low[at-2]))) {
			continue
		}
		if at > 0 && end < len(low) && low[end] == low[at-1] &&
			(low[end] == '"' || low[end] == '\'') {
			end++
		}
		if end < len(low) && low[end] == '=' {
			s := low[end+1:]
			if s != "" && (s[0] == '"' || s[0] == '\'') {
				s, _, _ = strings.Cut(s[1:], s[:1])
			} else if k := strings.IndexAny(s, " \t;|&"); k >= 0 {
				s = s[:k]
			}
			vals = append(vals, s)
		} else if r := strings.TrimLeft(low[end:], " \t"); strings.HasPrefix(
			r, ":") && !strings.HasPrefix(r, "::") {
			vals = append(vals, unquoteYAML(r[1:]))
		}
	}
	return vals
}
