package security

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"sync"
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

/** JWTService implements HS256 JWT signing, constant-time verification, and revocation. */
type JWTService struct {
	secret  []byte
	ttl     time.Duration
	mu      sync.RWMutex
	revoked map[string]int64
}

/** NewJWTService creates an HS256 JWTService configured with secret and TTL. */
func NewJWTService(secret string, ttl time.Duration) *JWTService {
	return &JWTService{secret: []byte(secret), ttl: ttl, revoked: make(map[string]int64)}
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

/** Verify validates token signature, algorithm, expiration, and revocation status. */
func (svc *JWTService) Verify(token string) (int64, error) {
	parts := strings.Split(token, ".")
	if svc.isRevoked(token) || len(parts) != 3 {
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

/** Revoke adds token to the denylist on logout and prunes expired entries. */
func (svc *JWTService) Revoke(token string) {
	svc.mu.Lock()
	defer svc.mu.Unlock()
	now := time.Now().UTC().Unix()
	for revokedToken, exp := range svc.revoked {
		if now >= exp {
			delete(svc.revoked, revokedToken)
		}
	}
	svc.revoked[token] = time.Now().UTC().Add(svc.ttl).Unix()
}

/** isRevoked checks whether token has been invalidated in the denylist. */
func (svc *JWTService) isRevoked(token string) bool {
	svc.mu.RLock()
	defer svc.mu.RUnlock()
	_, found := svc.revoked[token]
	return found
}

/** sign computes the HMAC-SHA256 signature over the unsigned JWT segment. */
func (svc *JWTService) sign(unsigned string) []byte {
	mac := hmac.New(sha256.New, svc.secret)
	mac.Write([]byte(unsigned))
	return mac.Sum(nil)
}
