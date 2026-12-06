package security

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

const (
	pbkdf2Iterations = 210000
	pbkdf2SaltBytes  = 16
	pbkdf2KeyBytes   = 32
)

/**
 * PasswordHasher abstracts password hashing and constant-time verification (DIP).
 */
type PasswordHasher interface {
	Hash(password string) (string, error)
	Verify(password, encodedHash string) bool
}

/**
 * PBKDF2Hasher derives salted PBKDF2-HMAC-SHA256 digests for secure password storage.
 */
type PBKDF2Hasher struct {
	iterations int
}

/**
 * NewPBKDF2Hasher creates a PBKDF2Hasher using OWASP-recommended iterations.
 */
func NewPBKDF2Hasher() *PBKDF2Hasher {
	return &PBKDF2Hasher{iterations: pbkdf2Iterations}
}

/**
 * Hash generates a random salt and derives an encoded pbkdf2$iter$salt$hash digest.
 */
func (hasher *PBKDF2Hasher) Hash(password string) (string, error) {
	if password == "" {
		return "", errors.New("password cannot be empty")
	}

	salt := make([]byte, pbkdf2SaltBytes)

	if _, randomError := rand.Read(salt); randomError != nil {
		return "", randomError
	}

	derivedKey, deriveError := pbkdf2.Key(sha256.New, password, salt, hasher.iterations, pbkdf2KeyBytes)
	if deriveError != nil {
		return "", deriveError
	}

	return fmt.Sprintf(
		"pbkdf2$%d$%s$%s",
		hasher.iterations,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(derivedKey),
	), nil
}

/**
 * Verify checks a plaintext password against an encoded PBKDF2 hash in constant time.
 */
func (hasher *PBKDF2Hasher) Verify(password, encodedHash string) bool {
	parts := strings.Split(encodedHash, "$")
	if len(parts) != 4 || parts[0] != "pbkdf2" {
		return false
	}

	iterations, parseError := strconv.Atoi(parts[1])
	if parseError != nil || iterations < 10000 {
		return false
	}

	salt, saltError := base64.RawStdEncoding.DecodeString(parts[2])
	if saltError != nil || len(salt) < pbkdf2SaltBytes {
		return false
	}

	expected, expectedError := base64.RawStdEncoding.DecodeString(parts[3])
	if expectedError != nil || len(expected) == 0 {
		return false
	}

	derived, deriveError := pbkdf2.Key(sha256.New, password, salt, iterations, len(expected))
	if deriveError != nil {
		return false
	}

	return subtle.ConstantTimeCompare(derived, expected) == 1
}
