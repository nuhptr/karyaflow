package security

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

/** ErrInvalidToken is returned when a JWT fails signature, expiry, or revocation checks. */
var ErrInvalidToken = errors.New("invalid or expired token")

/** TokenService defines JWT issuance, verification, and logout revocation (DIP). */
type TokenService interface {
	Generate(userID int64) (string, error)
	Verify(token string) (int64, error)
	Revoke(token string)
}

/** jwtClaims holds the subject user identifier and token lifetime bounds. */
type jwtClaims struct {
	Subject   int64 `json:"sub"`
	IssuedAt  int64 `json:"iat"`
	ExpiresAt int64 `json:"exp"`
}

/** JWTService implements HS256 JWT signing, verification, and denylist-backed revocation. */
type JWTService struct {
	secret     []byte
	timeToLive time.Duration
	denylist   TokenDenylist
}

/** NewJWTService creates an HS256 JWTService with an in-memory denylist. */
func NewJWTService(secret string, timeToLive time.Duration) *JWTService {
	return NewJWTServiceWithDenylist(secret, timeToLive, NewMemoryDenylist())
}

/** NewJWTServiceWithDenylist injects a TokenDenylist so revocation can be persisted (DIP). */
func NewJWTServiceWithDenylist(secret string, timeToLive time.Duration, denylist TokenDenylist) *JWTService {
	if denylist == nil {
		denylist = NewMemoryDenylist()
	}

	return &JWTService{secret: []byte(secret), timeToLive: timeToLive, denylist: denylist}
}

/** Generate mints a signed HS256 JWT encoding userID and expiration claims. */
func (service *JWTService) Generate(userID int64) (string, error) {
	now := time.Now().UTC()
	headerBytes, _ := json.Marshal(map[string]string{"alg": "HS256", "typ": "JWT"})
	claimsBytes, marshalError := json.Marshal(jwtClaims{
		Subject:   userID,
		IssuedAt:  now.Unix(),
		ExpiresAt: now.Add(service.timeToLive).Unix(),
	})
	if marshalError != nil {
		return "", marshalError
	}

	unsigned := base64.RawURLEncoding.EncodeToString(headerBytes) + "." + base64.RawURLEncoding.EncodeToString(claimsBytes)

	return unsigned + "." + base64.RawURLEncoding.EncodeToString(service.sign(unsigned)), nil
}

/** Verify validates signature, algorithm, expiry, and the injected denylist (fail closed on denylist errors). */
func (service *JWTService) Verify(token string) (int64, error) {
	revoked, denylistError := service.denylist.IsRevoked(context.Background(), token)
	parts := strings.Split(token, ".")
	if denylistError != nil || revoked || len(parts) != 3 {
		return 0, ErrInvalidToken
	}

	signature, decodeError := base64.RawURLEncoding.DecodeString(parts[2])
	if decodeError != nil || subtle.ConstantTimeCompare(signature, service.sign(parts[0]+"."+parts[1])) != 1 {
		return 0, ErrInvalidToken
	}

	var header map[string]string
	var claims jwtClaims

	if decodeSegment(parts[0], &header) != nil || header["alg"] != "HS256" || decodeSegment(parts[1], &claims) != nil {
		return 0, ErrInvalidToken
	}

	if claims.Subject <= 0 || time.Now().UTC().Unix() >= claims.ExpiresAt {
		return 0, errors.Join(ErrInvalidToken, errors.New("token expired"))
	}

	return claims.Subject, nil
}

/** Revoke adds the token digest to the injected denylist until its natural expiry. */
func (service *JWTService) Revoke(token string) {
	_ = service.denylist.Revoke(context.Background(), token, time.Now().UTC().Add(service.timeToLive))
}

/** sign computes the HMAC-SHA256 signature over the unsigned JWT segment. */
func (service *JWTService) sign(unsigned string) []byte {
	hmacHasher := hmac.New(sha256.New, service.secret)
	hmacHasher.Write([]byte(unsigned))

	return hmacHasher.Sum(nil)
}

/** decodeSegment base64url-decodes a JWT segment and unmarshals its JSON into target. */
func decodeSegment(encoded string, target any) error {
	rawBytes, decodeError := base64.RawURLEncoding.DecodeString(encoded)
	if decodeError != nil {
		return decodeError
	}

	return json.Unmarshal(rawBytes, target)
}
