// Package token creates opaque random tokens (sessions, invitations).
// Only the SHA-256 hash is stored, so a database leak doesn't leak usable tokens.
package token

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
)

// New returns a random URL-safe token and its hash for storage.
func New() (raw, hash string) {
	raw = rand.Text() + rand.Text() // 2 × 128 bits, base32
	return raw, Hash(raw)
}

// Random returns n random bytes encoded as URL-safe base64 (for OAuth state/nonce).
func Random(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func Hash(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
