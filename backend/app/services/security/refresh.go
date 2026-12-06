package security

import (
	"context"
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
	repository repositories.RefreshTokenRepository
	timeToLive time.Duration
}

/** NewRefreshService constructs a rotating refresh token service with an injected repository. */
func NewRefreshService(repository repositories.RefreshTokenRepository, timeToLive time.Duration) *RefreshService {
	return &RefreshService{repository: repository, timeToLive: timeToLive}
}

/** Issue creates a new token family and returns its first opaque refresh token. */
func (service *RefreshService) Issue(requestContext context.Context, userID int64) (string, error) {
	familyID, randomError := randomHex(16)
	if randomError != nil {
		return "", randomError
	}

	return service.issueInFamily(requestContext, userID, familyID)
}

/**
 * Rotate validates and consumes the presented token, then issues a successor
 * in the same family; reuse of a consumed token revokes the whole family.
 */
func (service *RefreshService) Rotate(requestContext context.Context, presented string) (int64, string, error) {
	if presented == "" {
		return 0, "", ErrInvalidRefreshToken
	}

	hash := HashToken(presented)
	record, queryError := service.repository.FindRefreshToken(requestContext, hash)
	if queryError != nil {
		return 0, "", ErrInvalidRefreshToken
	}

	if record.Used || !time.Now().UTC().Before(record.ExpiresAt) {
		if record.Used {
			_ = service.repository.DeleteRefreshTokenFamily(requestContext, record.FamilyID)
		}

		return 0, "", ErrInvalidRefreshToken
	}

	if updateError := service.repository.MarkRefreshTokenUsed(requestContext, hash); updateError != nil {
		return 0, "", ErrInvalidRefreshToken
	}

	newToken, issueError := service.issueInFamily(requestContext, record.UserID, record.FamilyID)
	if issueError != nil {
		return 0, "", issueError
	}

	return record.UserID, newToken, nil
}

/** RevokeFamily deletes every refresh token belonging to the presented token's family. */
func (service *RefreshService) RevokeFamily(requestContext context.Context, presented string) {
	if presented == "" {
		return
	}

	record, queryError := service.repository.FindRefreshToken(requestContext, HashToken(presented))
	if queryError != nil {
		return
	}

	_ = service.repository.DeleteRefreshTokenFamily(requestContext, record.FamilyID)
}

/** issueInFamily stores the digest of a fresh token and returns the raw token to the caller. */
func (service *RefreshService) issueInFamily(requestContext context.Context, userID int64, familyID string) (string, error) {
	rawToken, randomError := randomToken()
	if randomError != nil {
		return "", randomError
	}

	record := models.RefreshToken{
		Hash: HashToken(rawToken), UserID: userID, FamilyID: familyID,
		ExpiresAt: time.Now().UTC().Add(service.timeToLive),
	}

	if saveError := service.repository.SaveRefreshToken(requestContext, record); saveError != nil {
		return "", saveError
	}

	return rawToken, nil
}
