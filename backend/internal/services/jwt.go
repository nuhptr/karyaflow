package services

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

// TokenService defines JWT generation, verification, and revocation (DIP).
type TokenService interface {
	Generate(userID int64) (string, error)
	Verify(token string) (int64, error)
	Revoke(token string)
}

type jwtHeader struct {
	Alg string `json:"alg"`
	Typ string `json:"typ"`
}

type jwtClaims struct {
	Sub int64 `json:"sub"`
	Iat int64 `json:"iat"`
	Exp int64 `json:"exp"`
}

// JWTService implements HS256 JWT signing/verification with a revocation denylist.
type JWTService struct {
	secret  []byte
	ttl     time.Duration
	mu      sync.RWMutex
	revoked map[string]int64
}

// NewJWTService creates a new HS256 JWTService with the given secret and TTL.
func NewJWTService(secret string, ttl time.Duration) *JWTService {
	return &JWTService{
		secret:  []byte(secret),
		ttl:     ttl,
		revoked: make(map[string]int64),
	}
}

func (j *JWTService) Generate(userID int64) (string, error) {
	now := time.Now().UTC()
	hdr, _ := json.Marshal(jwtHeader{Alg: "HS256", Typ: "JWT"})
	clm, err := json.Marshal(jwtClaims{Sub: userID, Iat: now.Unix(), Exp: now.Add(j.ttl).Unix()})
	if err != nil {
		return "", err
	}
	enc := base64.RawURLEncoding
	unsigned := enc.EncodeToString(hdr) + "." + enc.EncodeToString(clm)
	return unsigned + "." + enc.EncodeToString(j.sign(unsigned)), nil
}

func (j *JWTService) Verify(token string) (int64, error) {
	parts := strings.Split(token, ".")
	if j.isRevoked(token) || len(parts) != 3 {
		return 0, ErrUnauthorized
	}
	enc := base64.RawURLEncoding
	sig, err := enc.DecodeString(parts[2])
	if err != nil || subtle.ConstantTimeCompare(sig, j.sign(parts[0]+"."+parts[1])) != 1 {
		return 0, ErrUnauthorized
	}
	var hdr jwtHeader
	if hb, err := enc.DecodeString(parts[0]); err != nil || json.Unmarshal(hb, &hdr) != nil || hdr.Alg != "HS256" {
		return 0, ErrUnauthorized
	}
	var clm jwtClaims
	if cb, err := enc.DecodeString(parts[1]); err != nil || json.Unmarshal(cb, &clm) != nil {
		return 0, ErrUnauthorized
	}
	if clm.Sub <= 0 || time.Now().UTC().Unix() >= clm.Exp {
		return 0, errors.Join(ErrUnauthorized, errors.New("token expired"))
	}
	return clm.Sub, nil
}

func (j *JWTService) Revoke(token string) {
	j.mu.Lock()
	defer j.mu.Unlock()
	now := time.Now().UTC().Unix()
	for k, exp := range j.revoked {
		if now >= exp {
			delete(j.revoked, k)
		}
	}
	j.revoked[token] = time.Now().UTC().Add(j.ttl).Unix()
}

func (j *JWTService) isRevoked(token string) bool {
	j.mu.RLock()
	defer j.mu.RUnlock()
	_, ok := j.revoked[token]
	return ok
}

func (j *JWTService) sign(unsigned string) []byte {
	mac := hmac.New(sha256.New, j.secret)
	mac.Write([]byte(unsigned))
	return mac.Sum(nil)
}
