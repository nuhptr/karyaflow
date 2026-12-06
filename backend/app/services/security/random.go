package security

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
)

/** randomToken returns 32 cryptographically random bytes as a URL-safe base64 string. */
func randomToken() (string, error) {
	buffer := make([]byte, 32)

	if _, randomError := rand.Read(buffer); randomError != nil {
		return "", randomError
	}

	return base64.RawURLEncoding.EncodeToString(buffer), nil
}

/** randomHex returns byteCount cryptographically random bytes encoded as lowercase hex. */
func randomHex(byteCount int) (string, error) {
	buffer := make([]byte, byteCount)

	if _, randomError := rand.Read(buffer); randomError != nil {
		return "", randomError
	}

	return hex.EncodeToString(buffer), nil
}
