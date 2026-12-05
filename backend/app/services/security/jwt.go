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

/** jwtHeader encodes the JOSE algorithm and token type metadata. */
type jwtHeader struct {
	Alg string `json:"alg"`
	Typ string `json:"typ"`
}

/** jwtClaims holds the subject user identifier and token lifetime bounds. */
type jwtClaims struct {
	Sub int64 `json:"sub"`
	Iat int64 `json:"iat"`
	Exp int64 `json:"exp"`
}

/** JWTService implements HS256 JWT signing, verification, and denylist-backed revocation. */
type JWTService struct {
	secret   []byte
	ttl      time.Duration
	denylist TokenDenylist
}

/** NewJWTService creates an HS256 JWTService with an in-memory denylist. */
func NewJWTService(secret string, ttl time.Duration) *JWTService {
	return NewJWTServiceWithDenylist(secret, ttl, newMemoryDenylist())
}

/** NewJWTServiceWithDenylist injects a TokenDenylist so revocation can be persisted (DIP). */
func NewJWTServiceWithDenylist(secret string, ttl time.Duration, denylist TokenDenylist) *JWTService {
	if denylist == nil {
		denylist = newMemoryDenylist()
	}
	return &JWTService{secret: []byte(secret), ttl: ttl, denylist: denylist}
}

/** Generate mints a signed HS256 JWT encoding userID and expiration claims. */
func (svc *JWTService) Generate(userID int64) (string, error) {
	now := time.Now().UTC()
	headerBytes, _ := json.Marshal(jwtHeader{Alg: "HS256", Typ: "JWT"})
	claimsBytes, err := json.Marshal(jwtClaims{Sub: userID, Iat: now.Unix(), Exp: now.Add(svc.ttl).Unix()})
	if err != nil {
		return "", err
	}
	encoder := base64.RawURLEncoding
	unsigned := encoder.EncodeToString(headerBytes) + "." + encoder.EncodeToString(claimsBytes)
	return unsigned + "." + encoder.EncodeToString(svc.sign(unsigned)), nil
}

/** Verify validates signature, algorithm, expiry, and the injected denylist (fail closed on denylist errors). */
func (svc *JWTService) Verify(token string) (int64, error) {
	revoked, err := svc.denylist.IsRevoked(context.Background(), token)
	if err != nil || revoked {
		return 0, ErrInvalidToken
	}
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return 0, ErrInvalidToken
	}
	encoder := base64.RawURLEncoding
	sig, err := encoder.DecodeString(parts[2])
	if err != nil || subtle.ConstantTimeCompare(sig, svc.sign(parts[0]+"."+parts[1])) != 1 {
		return 0, ErrInvalidToken
	}
	var hdr jwtHeader
	if hdrBytes, err := encoder.DecodeString(parts[0]); err != nil || json.Unmarshal(hdrBytes, &hdr) != nil || hdr.Alg != "HS256" {
		return 0, ErrInvalidToken
	}
	var claims jwtClaims
	if clmBytes, err := encoder.DecodeString(parts[1]); err != nil || json.Unmarshal(clmBytes, &claims) != nil {
		return 0, ErrInvalidToken
	}
	if claims.Sub <= 0 || time.Now().UTC().Unix() >= claims.Exp {
		return 0, errors.Join(ErrInvalidToken, errors.New("token expired"))
	}
	return claims.Sub, nil
}

/** Revoke adds the token digest to the injected denylist until its natural expiry. */
func (svc *JWTService) Revoke(token string) {
	_ = svc.denylist.Revoke(context.Background(), token, time.Now().UTC().Add(svc.ttl))
}

/** sign computes the HMAC-SHA256 signature over the unsigned JWT segment. */
func (svc *JWTService) sign(unsigned string) []byte {
	mac := hmac.New(sha256.New, svc.secret)
	mac.Write([]byte(unsigned))
	return mac.Sum(nil)
}
