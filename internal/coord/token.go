// SPDX-License-Identifier: Apache-2.0
package coord

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

// tokenBytes is the size of the random token before hex encoding.
const tokenBytes = 32

// randRead fills the token bytes. It is a variable only so a test can
// make it fail.
var randRead = rand.Read

// openFile opens the new token file. It is a variable only so a test
// can make it fail.
var openFile = os.OpenFile

// LoadOrCreateToken returns the bearer token stored at path. When the
// file is missing it makes a new random token and writes it as an
// owner-only file. The token never appears in an error.
func LoadOrCreateToken(path string) (string, error) {
	tok, err := loadToken(path)
	if !errors.Is(err, fs.ErrNotExist) {
		return tok, err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("cannot make token folder %s: %w; fix: "+
			"check the folder permissions", dir, err)
	}
	raw := make([]byte, tokenBytes)
	if _, err := randRead(raw); err != nil {
		return "", fmt.Errorf("cannot make a random token: %w; fix: "+
			"check the system random source", err)
	}
	tok = hex.EncodeToString(raw)
	f, err := openFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL,
		0o600)
	if errors.Is(err, fs.ErrExist) {
		return loadToken(path)
	}
	if err != nil {
		return "", fmt.Errorf("cannot create token file %s: %w; fix: "+
			"check the folder permissions", path, err)
	}
	if err := writeAndClose(f, []byte(tok+"\n")); err != nil {
		if rerr := removeFile(path); rerr != nil {
			err = errors.Join(err, rerr)
		}
		return "", fmt.Errorf("cannot write token file %s: %w; fix: "+
			"check free disk and restart lm-coord serve", path, err)
	}
	return tok, nil
}

// loadToken reads and checks an existing token file. A missing file
// returns an error that matches fs.ErrNotExist.
func loadToken(path string) (string, error) {
	data, err := readLimited(path, 1024)
	if tokenMissing(err) {
		return "", errors.Join(fs.ErrNotExist, err)
	}
	if err != nil || !validToken(strings.TrimSpace(string(data))) {
		return "", fmt.Errorf("token file %s is damaged; fix: delete "+
			"it and restart lm-coord serve", path)
	}
	return strings.TrimSpace(string(data)), nil
}

// tokenMissing reports whether a read error means there is no token
// file yet. On Linux a path through a regular file fails with ENOTDIR
// instead of ENOENT, so both count as missing; LoadOrCreateToken then
// reports the folder it cannot make (issues #17 and #20). Example:
// "file/sub/token", where "file" is a file, is missing, not damaged.
func tokenMissing(err error) bool {
	return errors.Is(err, fs.ErrNotExist) ||
		errors.Is(err, syscall.ENOTDIR)
}

// validToken reports whether s is 64 lowercase hex characters.
func validToken(s string) bool {
	return isHex64(s)
}

// isHex64 reports whether s holds 64 lower-case hexadecimal digits.
func isHex64(s string) bool {
	if len(s) != 2*tokenBytes {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

// TokenEqual compares two tokens in constant time. Tokens of
// different length are never equal.
func TokenEqual(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}
