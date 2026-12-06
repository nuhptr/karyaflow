package security

import (
	"context"
	"errors"
	"time"

	"github.com/nuhptr/karyaflow/backend/app/models"
	"github.com/nuhptr/karyaflow/backend/app/repositories"
)

/** ErrInvalidResetToken is returned for unknown, expired, or already consumed password reset tokens. */
var ErrInvalidResetToken = errors.New("invalid or expired reset token")

/**
 * PasswordResetService issues single-use password reset tokens whose SHA-256
 * digests alone are stored with a bounded expiration window.
 */
type PasswordResetService struct {
	repository repositories.PasswordResetRepository
	timeToLive time.Duration
}

/** NewPasswordResetService constructs a password reset token service with an injected repository. */
func NewPasswordResetService(repository repositories.PasswordResetRepository, timeToLive time.Duration) *PasswordResetService {
	return &PasswordResetService{repository: repository, timeToLive: timeToLive}
}

/** Issue generates a cryptographically random reset token, stores its SHA-256 digest, and returns the raw token. */
func (service *PasswordResetService) Issue(requestContext context.Context, userID int64) (string, error) {
	rawToken, randomError := randomToken()
	if randomError != nil {
		return "", randomError
	}

	record := models.PasswordResetToken{
		Hash:      HashToken(rawToken),
		UserID:    userID,
		ExpiresAt: time.Now().UTC().Add(service.timeToLive),
	}

	if saveError := service.repository.SavePasswordResetToken(requestContext, record); saveError != nil {
		return "", saveError
	}

	return rawToken, nil
}

/** Consume validates a raw reset token by its SHA-256 digest, marks it used atomically, and returns the user ID. */
func (service *PasswordResetService) Consume(requestContext context.Context, rawToken string) (int64, error) {
	if rawToken == "" {
		return 0, ErrInvalidResetToken
	}

	hash := HashToken(rawToken)
	record, queryError := service.repository.FindPasswordResetToken(requestContext, hash)
	if queryError != nil {
		return 0, ErrInvalidResetToken
	}

	if record.Used || !time.Now().UTC().Before(record.ExpiresAt) {
		return 0, ErrInvalidResetToken
	}

	if consumeError := service.repository.ConsumePasswordResetToken(requestContext, hash); consumeError != nil {
		return 0, ErrInvalidResetToken
	}

	return record.UserID, nil
}
