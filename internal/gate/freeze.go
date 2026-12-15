// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

// freezeTimeout bounds one GitHub state read. A read that has not
// answered by then counts as unreadable, and no commit or push is
// made (spec 00 §3.9.1, TC-163). The value is 60 seconds, written as
// nanoseconds with no operator, so no unreachable mutant exists here.
var freezeTimeout = time.Duration(60_000_000_000)

// ghCommand is the GitHub CLI the freeze check reads state with. A
// test replaces it with the test binary.
var ghCommand = "gh"

// ghRun is one heavy-workflow run, as gh run list prints it.
type ghRun struct {
	DatabaseID int64  `json:"databaseId"`
	HeadSHA    string `json:"headSha"`
	Status     string `json:"status"`
	Conclusion string `json:"conclusion"`
	CreatedAt  string `json:"createdAt"`
	Event      string `json:"event"`
}

// ghIssue is one open issue, as gh issue list prints it.
type ghIssue struct {
	Number int       `json:"number"`
	Title  string    `json:"title"`
	State  string    `json:"state"`
	Labels []ghLabel `json:"labels"`
}

// ghLabel is one issue label.
type ghLabel struct {
	Name string `json:"name"`
}

// heldLabel marks an issue the owner holds open under E-97: its
// failures since it last opened all have no repository cause, and a
// nightly or hand-started heavy run on main has passed. It blocks
// releases, not commits.
const heldLabel = "held-for-owner"

// freezeState is what one GitHub state read learned.
type freezeState struct {
	Remote   string
	Repo     string
	Branch   string
	Unpushed int
	Runs     []ghRun
	Issues   []ghIssue
}

// CheckFreeze reads the GitHub state and refuses a commit while main
// is red, unless the commit is the fix (spec 00 §3.9.1, TC-102,
// TC-162 to TC-164). In push mode it checks the commit being pushed
// against the remote state before the push; it never stacks a commit
// on an unchecked base.
func CheckFreeze(root, messagePath string, push bool) error {
	return CheckFreezeWithURL(root, messagePath, "", push)
}

// CheckFreezeWithURL is CheckFreeze with an optional resolved push
// URL from the pre-push hook ($2), checked against origin's one
// resolved push URL.
func CheckFreezeWithURL(root, messagePath, givenURL string,
	push bool) error {
	st, err := readFreezeState(root, givenURL, push)
	if err != nil {
		return err
	}
	msg, changed, deleted, err := readFreezeChange(root, messagePath, push)
	if err != nil {
		return err
	}
	v, err := freezeStatus(st, msg, push)
	if err != nil || v.why == "" {
		return err
	}
	rawText, cleanText, err := stripFreezeMessage(root, msg, push)
	if err != nil {
		return fmt.Errorf("%s; %v", v.why, err)
	}
	return fixDecision(v.blocking, st.Repo, rawText, cleanText,
		changed, deleted, push, v.why)
}

func readFreezeChange(root, messagePath string,
	push bool) (string, []string, []string, error) {
	if !push {
		msg, err := readMessage(messagePath)
		if err != nil {
			return "", nil, nil, err
		}
		changed, deleted, err := stagedPaths(root)
		return msg, changed, deleted, err
	}
	msg, err := gitCapped(root, MaxScanBytes, "log", "-1",
		"--format=%B", "HEAD")
	if err != nil {
		return "", nil, nil, fmt.Errorf("cannot read the pushed "+
			"commit message: %v", err)
	}
	changed, deleted, err := pushedPaths(root)
	return msg, changed, deleted, err
}

// readFreezeState reads the branch, origin/main, the heavy runs on
// main, and the open ci-failure issues in one bounded read.
func readFreezeState(root, givenURL string, push bool) (freezeState, error) {
	var st freezeState
	branch, repo, err := checkFreezeRepo(root, givenURL, push)
	if err != nil {
		return st, err
	}
	st.Branch, st.Repo = branch, repo
	ctx, cancel := context.WithTimeout(context.Background(),
		freezeTimeout)
	defer cancel()
	ref := freezeRefName()
	defer dropFreezeRef(root, ref)
	if err := fetchFreezeMain(ctx, root, ref); err != nil {
		return st, err
	}
	remote, err := readFreezeRef(root, ref)
	if err != nil {
		return st, err
	}
	st.Remote = remote
	n, err := unpushedCount(root, st.Remote)
	if err != nil {
		return st, err
	}
	st.Unpushed = n
	if err := readFreezeGitHub(ctx, root, &st); err != nil {
		return st, err
	}
	return st, nil
}

func checkFreezeRepo(root, givenURL string,
	push bool) (string, string, error) {
	rawBranch, err := git(root, "symbolic-ref", "--short", "-q", "HEAD")
	if err != nil {
		return "", "", fmt.Errorf("cannot read the current branch: %v",
			err)
	}
	branch := strings.TrimSpace(rawBranch)
	if branch != "main" {
		return "", "", fmt.Errorf("only main may be committed or pushed")
	}
	if g, err := graftsWithin(root, gitTimeout); err != nil {
		return "", "", err
	} else if g {
		return "", "", fmt.Errorf("the repository has an " +
			"info/grafts or shallow file; the freeze check " +
			"cannot trust the history")
	}
	if push && givenURL != "" {
		if err := checkResolvedPushURL(root, givenURL); err != nil {
			return "", "", err
		}
	}
	repo, err := freezeRepoSlug(root)
	return branch, repo, err
}

// readFreezeRef reads the commit the private fetch ref holds.
func readFreezeRef(root, ref string) (string, error) {
	out, err := git(root, "rev-parse", "--verify",
		ref+"^{commit}")
	if err != nil {
		return "", fmt.Errorf("cannot read origin/main: %v", err)
	}
	sha := strings.TrimSpace(out)
	if !isObjectID(sha) {
		return "", fmt.Errorf("cannot read origin/main: not a commit")
	}
	return sha, nil
}

// freezeSeq distinguishes concurrent freeze reads within the same tick.
var freezeSeq atomic.Uint64

// freezeRefName makes a unique ref, so a concurrent fetch cannot
// replace the state read.
func freezeRefName() string {
	return fmt.Sprintf("refs/lm-freeze/%d-%d-%d", os.Getpid(),
		time.Now().UnixNano(), freezeSeq.Add(1))
}

// dropFreezeRef removes a private ref after the read.
func dropFreezeRef(root, ref string) {
	_, _ = git(root, "update-ref", "-d", ref)
}

// stagedPaths lists the staged change: the paths that remain and the
// paths it deletes. A deleted test never counts as a test, and a
// deletion of code clears the documentation-only exemption.
func stagedPaths(root string) ([]string, []string, error) {
	idx, err := LoadIndex(root)
	if err != nil {
		return nil, nil, fmt.Errorf(
			"cannot read the staged change: %v", err)
	}
	changed := make([]string, 0, len(idx.Entries))
	deleted := make([]string, 0)
	for _, e := range idx.Entries {
		if e.Deleted {
			deleted = append(deleted, e.Path)
		} else {
			changed = append(changed, e.Path)
		}
	}
	return changed, deleted, nil
}

// fetchFreezeMain reads the newest main from the origin push URL, so
// the check reads the repository a push would reach, not a fork named
// by the fetch URL. The private ref keeps the read atomic.
func fetchFreezeMain(ctx context.Context, root, ref string) error {
	url, err := pushURL(root)
	if err != nil {
		return err
	}
	args := []string{"fetch", "--quiet", "--no-tags", url,
		"refs/heads/main:" + ref}
	cmd := exec.CommandContext(ctx, "git", gitArgs(root, args)...)
	cmd.WaitDelay = waitDelay
	cmd.Env = append(safeEnv(), "GIT_TERMINAL_PROMPT=0")
	cw := &cappedWriter{max: 4096}
	cmd.Stderr = cw
	if err := cmd.Run(); err != nil {
		stderr := ""
		if ctx.Err() == nil {
			stderr = redactCreds(cw.text())
		}
		return freezeFail(ctx, "origin/main", stderr)
	}
	return nil
}

// unpushedCount counts the local commits that did not reach GitHub.
func unpushedCount(root, remote string) (int, error) {
	out, err := git(root, "rev-list", "--count", remote+"..HEAD")
	if err != nil {
		return 0, fmt.Errorf("cannot check for unpushed commits: %v",
			err)
	}
	n, err := strconv.Atoi(strings.TrimSpace(out))
	if err != nil {
		return 0, fmt.Errorf("cannot check for unpushed commits: %v",
			err)
	}
	if n < 0 {
		return 0, errors.New(
			"cannot check for unpushed commits: a negative count")
	}
	return n, nil
}

// freezeRepoSlug returns the origin owner/repo for gh --repo. A test
// replaces it with a fixed slug.
var freezeRepoSlug = githubSlug
