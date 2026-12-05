package security

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"time"

	"github.com/nuhptr/karyaflow/backend/app/models"
	"github.com/nuhptr/karyaflow/backend/app/repositories"
)

/** ErrInvalidRefreshToken is returned for unknown, expired, reused, or revoked refresh tokens. */
var ErrInvalidRefreshToken = errors.New("invalid refresh token")

/**
 * RefreshService issues opaque rotating refresh tokens whose digests alone
 * are stored, with reuse detection revoking the entire token family.
 */
type RefreshService struct {
	repo repositories.RefreshTokenRepository
	ttl  time.Duration
}

/** NewRefreshService constructs a rotating refresh token service with an injected repository. */
func NewRefreshService(repo repositories.RefreshTokenRepository, ttl time.Duration) *RefreshService {
	return &RefreshService{repo: repo, ttl: ttl}
}

/** Issue creates a new token family and returns its first opaque refresh token. */
func (svc *RefreshService) Issue(ctx context.Context, userID int64) (string, error) {
	familyID, err := randomHex(16)
	if err != nil {
		return "", err
	}
	return svc.issueInFamily(ctx, userID, familyID)
}

/**
 * Rotate validates and consumes the presented token, then issues a successor
 * in the same family; reuse of a consumed token revokes the whole family.
 */
func (svc *RefreshService) Rotate(ctx context.Context, presented string) (int64, string, error) {
	if presented == "" {
		return 0, "", ErrInvalidRefreshToken
	}
	hash := HashToken(presented)
	record, err := svc.repo.FindRefreshToken(ctx, hash)
	if err != nil {
		return 0, "", ErrInvalidRefreshToken
	}
	if record.Used || !time.Now().UTC().Before(record.ExpiresAt) {
		if record.Used {
			_ = svc.repo.DeleteRefreshTokenFamily(ctx, record.FamilyID)
		}
		return 0, "", ErrInvalidRefreshToken
	}
	if err := svc.repo.MarkRefreshTokenUsed(ctx, hash); err != nil {
		return 0, "", ErrInvalidRefreshToken
	}
	newToken, err := svc.issueInFamily(ctx, record.UserID, record.FamilyID)
	if err != nil {
		return 0, "", err
	}
	return record.UserID, newToken, nil
}

/** RevokeFamily deletes every refresh token belonging to the presented token's family. */
func (svc *RefreshService) RevokeFamily(ctx context.Context, presented string) {
	if presented == "" {
		return
	}
	record, err := svc.repo.FindRefreshToken(ctx, HashToken(presented))
	if err != nil {
		return
	}
	_ = svc.repo.DeleteRefreshTokenFamily(ctx, record.FamilyID)
}

/** issueInFamily stores the digest of a fresh token and returns the raw token to the caller. */
func (svc *RefreshService) issueInFamily(ctx context.Context, userID int64, familyID string) (string, error) {
	rawToken, err := randomToken()
	if err != nil {
		return "", err
	}
	record := models.RefreshToken{
		Hash: HashToken(rawToken), UserID: userID, FamilyID: familyID,
		ExpiresAt: time.Now().UTC().Add(svc.ttl),
	}
	if err := svc.repo.SaveRefreshToken(ctx, record); err != nil {
		return "", err
	}
	return rawToken, nil
}

/** randomToken returns 32 cryptographically random bytes as a URL-safe base64 string. */
func randomToken() (string, error) {
	buffer := make([]byte, 32)
	if _, err := rand.Read(buffer); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buffer), nil
}

/** randomHex returns byteCount cryptographically random bytes encoded as lowercase hex. */
func randomHex(byteCount int) (string, error) {
	buffer := make([]byte, byteCount)
	if _, err := rand.Read(buffer); err != nil {
		return "", err
	}
	return hex.EncodeToString(buffer), nil
}
