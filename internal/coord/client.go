// SPDX-License-Identifier: Apache-2.0
package coord

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"strings"
	"syscall"
	"time"
)

// MaxReply caps how many bytes of one board reply the client reads:
// the 32 MiB state cap plus 1 MiB for the reply frame. Request
// bodies stay capped at MaxBody.
const MaxReply = 33 << 20

// clientTimeout bounds one call when Client.HTTP is nil.
const clientTimeout = time.Duration(30_000_000_000) // 30 s

// Retry timing after Client.Start: the first wait, the longest
// wait, and the default total (Client.RetryFor).
const (
	firstBackoff = time.Duration(100_000_000) // 100 ms
	maxBackoff   = time.Second
	startWait    = time.Duration(10_000_000_000) // 10 s
)

// Client forwards board operations to a running lm-coord server over
// loopback HTTP. Token is the bearer token; it never appears in an
// error.
type Client struct {
	Addr  string
	Token string
	HTTP  *http.Client
	// Reload, when set, reads the token before every attempt, so a
	// token file that a just-started server writes is picked up. An
	// error that wraps fs.ErrNotExist means "no server yet".
	Reload func() (string, error)
	// Start, when set, starts the board server. Do calls it at most
	// once, when the server refuses the connection or has written
	// no token yet, then retries for up to RetryFor.
	Start func() error
	// RetryFor bounds the retries after Start; 0 means 10 s.
	RetryFor time.Duration
	// sleep waits between retries; nil means time.Sleep. Tests set
	// it so they never wait.
	sleep func(time.Duration)
}

// Do sends req to POST http://Addr/coord and decodes the Reply. It
// refuses an address that is not a loopback IP literal before any
// network call, so the token never leaves the machine. When the
// server is down and Start is set, it starts it once and retries.
func (c *Client) Do(req Request) (Reply, error) {
	if err := CheckLoopback(c.Addr); err != nil {
		return Reply{}, fmt.Errorf("address %q is not a loopback IP; "+
			"fix: unset LM_COORD_ADDR or use %s", c.Addr, DefaultAddr)
	}
	body, err := marshalJSON(req)
	if err != nil {
		return Reply{}, fmt.Errorf("cannot encode the request: %v; "+
			"fix: report this as an lm-coord bug", err)
	}
	rep, err := c.try(body)
	if err == nil || c.Start == nil || !needsStart(err) {
		return rep, err
	}
	if serr := c.Start(); serr != nil {
		return Reply{}, fmt.Errorf("lm-coord is not running and "+
			"cannot start by itself: %w", serr)
	}
	return c.retry(body)
}

// retry repeats the call with a growing wait until it reaches the
// server, fails for another reason, or RetryFor is spent.
func (c *Client) retry(body []byte) (Reply, error) {
	limit := c.RetryFor
	if limit <= 0 {
		limit = startWait
	}
	sleep := c.sleep
	if sleep == nil {
		sleep = time.Sleep
	}
	wait, spent := min(firstBackoff, limit), time.Duration(0)
	for {
		sleep(wait)
		spent += wait
		rep, err := c.try(body)
		var te *tokenError
		again := needsStart(err) || errors.As(err, &te)
		if err == nil || !again || spent >= limit {
			return rep, err
		}
		wait = min(2*wait, maxBackoff, limit-spent)
	}
}

// try sends one attempt with a fresh request and the current token.
func (c *Client) try(body []byte) (Reply, error) {
	token := c.Token
	if c.Reload != nil {
		t, err := c.Reload()
		if err != nil {
			return Reply{}, &tokenError{err}
		}
		token = t
	}
	hr := newPost(c.Addr, body)
	hr.Header.Set("Content-Type", "application/json")
	hr.Header.Set("Authorization", "Bearer "+token)
	hc := c.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: clientTimeout}
	}
	resp, err := hc.Do(hr)
	if err != nil {
		return Reply{}, fmt.Errorf("cannot reach lm-coord at %s "+
			"(%w); fix: start it with lm-coord serve", c.Addr, err)
	}
	return readReply(resp)
}

// tokenError is a failed Reload. Right after Start, the server may
// still be writing the token file, so retry treats it as passing.
type tokenError struct{ err error }

func (e *tokenError) Error() string { return e.err.Error() }
func (e *tokenError) Unwrap() error { return e.err }

// needsStart reports whether err means no server is running yet:
// the connection was refused, the dial failed, or the token file
// does not exist.
func needsStart(err error) bool {
	if errors.Is(err, fs.ErrNotExist) ||
		errors.Is(err, syscall.ECONNREFUSED) {
		return true
	}
	var op *net.OpError
	return errors.As(err, &op) && op.Op == "dial"
}

// newPost builds POST http://addr/coord with body. addr has already
// passed CheckLoopback, so the URL is built from parts and cannot
// fail to parse.
func newPost(addr string, body []byte) *http.Request {
	u := &url.URL{Scheme: "http", Host: addr, Path: "/coord"}
	return &http.Request{
		Method:        http.MethodPost,
		URL:           u,
		Host:          addr,
		Header:        http.Header{},
		Body:          io.NopCloser(bytes.NewReader(body)),
		ContentLength: int64(len(body)),
	}
}

// errReplyCap is the plain refusal for a reply over MaxReply.
var errReplyCap = errors.New(
	"board reply over 33 MiB; fix: finish or cancel tasks")

// readCapped reads at most MaxReply bytes of r. When the cap is
// reached and one more byte remains, it fails with errReplyCap
// instead of handing a cut JSON text to the decoder.
func readCapped(r io.Reader) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, MaxReply))
	if err != nil || int64(len(data)) < MaxReply {
		return data, err
	}
	var one [1]byte
	n, err := io.ReadFull(r, one[:])
	if n > 0 {
		return nil, errReplyCap
	}
	if errors.Is(err, io.EOF) {
		return data, nil
	}
	return nil, err
}

// readReply checks the status and decodes at most MaxReply bytes.
func readReply(resp *http.Response) (Reply, error) {
	data, rerr := readCapped(resp.Body)
	cerr := resp.Body.Close()
	if errors.Is(rerr, errReplyCap) {
		return Reply{}, rerr
	}
	if rerr != nil {
		return Reply{}, fmt.Errorf("cannot read the lm-coord "+
			"answer: %v; fix: retry, or restart lm-coord serve", rerr)
	}
	if cerr != nil {
		return Reply{}, fmt.Errorf("cannot close the lm-coord "+
			"answer: %v; fix: retry, or restart lm-coord serve", cerr)
	}
	if resp.StatusCode == http.StatusUnauthorized {
		return Reply{}, fmt.Errorf("lm-coord refused the token; " +
			"fix: use the token in {VAULT}/coord/token")
	}
	if resp.StatusCode != http.StatusOK {
		return Reply{}, fmt.Errorf("lm-coord answered HTTP %d: %s",
			resp.StatusCode, firstLine(data))
	}
	var rep Reply
	if err := json.Unmarshal(data, &rep); err != nil {
		return Reply{}, fmt.Errorf("lm-coord sent a damaged answer: "+
			"%v; fix: check that --addr points at lm-coord, "+
			"not another server", err)
	}
	return rep, nil
}

// firstLine returns the first line of b, trimmed.
func firstLine(b []byte) string {
	s := string(b)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	return strings.TrimSpace(s)
}
