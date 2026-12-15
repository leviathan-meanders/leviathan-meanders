// SPDX-License-Identifier: Apache-2.0
package coord

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

// capBody serves a JSON reply padded with spaces to size bytes, then
// ends with end (io.EOF for a clean end).
type capBody struct {
	head string
	size int64
	off  int64
	end  error
}

func (b *capBody) Read(p []byte) (int, error) {
	if b.off >= b.size {
		return 0, b.end
	}
	n := int64(len(p))
	if rest := b.size - b.off; n > rest {
		n = rest
	}
	for i := int64(0); i < n; i++ {
		c := byte(' ')
		if at := b.off + i; at < int64(len(b.head)) {
			c = b.head[at]
		}
		p[i] = c
	}
	b.off += n
	return int(n), nil
}

func (b *capBody) Close() error { return nil }

// The client reads a reply of exactly MaxReply bytes, refuses one
// byte more with the plain cap message, and reports a read error
// that comes right at the cap.
func TestClientReplyCap(t *testing.T) {
	boom := errors.New("boom")
	cases := []struct {
		name string
		size int64
		end  error
		want string
	}{
		{"at cap", MaxReply, io.EOF, ""},
		{"over cap", MaxReply + 1, io.EOF,
			"board reply over 33 MiB; fix: finish or cancel tasks"},
		{"error at cap", MaxReply, boom, "cannot read"},
		{"small", 64, io.EOF, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			body := &capBody{head: `{"ok":true}`, size: tc.size,
				end: tc.end}
			c := &Client{Addr: "127.0.0.1:1", Token: clientTestToken,
				HTTP: &http.Client{Transport: clientRT{body}}}
			rep, err := c.Do(Request{Op: "board"})
			if tc.want == "" {
				if err != nil || !rep.OK {
					t.Fatalf("rep %+v err %v", rep, err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want %q", err, tc.want)
			}
		})
	}
}

// The cap is the 32 MiB state cap plus 1 MiB, and request bodies
// keep their own 1 MiB cap.
func TestMaxReplyValue(t *testing.T) {
	if MaxReply != 33<<20 || MaxBody != 1<<20 {
		t.Fatalf("MaxReply %d MaxBody %d", MaxReply, MaxBody)
	}
}
