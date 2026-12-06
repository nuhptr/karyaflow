package mongodb

import (
	"context"
	"errors"
	"time"

	"github.com/nuhptr/karyaflow/backend/app/models"
	"github.com/nuhptr/karyaflow/backend/app/repositories"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

var _ repositories.PasswordResetRepository = (*Store)(nil)

/**
 * SavePasswordResetToken inserts a hashed password reset token document;
 * duplicate digests surface as ErrConflict.
 */
func (store *Store) SavePasswordResetToken(requestContext context.Context, token models.PasswordResetToken) error {
	queryContext, cancel := context.WithTimeout(requestContext, store.timeout)
	defer cancel()

	if _, insertError := store.collection("password_reset_tokens").InsertOne(queryContext, token); insertError != nil {
		if mongo.IsDuplicateKeyError(insertError) {
			return repositories.ErrConflict
		}

		return insertError
	}

	return nil
}

/**
 * FindPasswordResetToken fetches a password reset token document by digest;
 * missing records surface as ErrNotFound.
 */
func (store *Store) FindPasswordResetToken(requestContext context.Context, hash string) (models.PasswordResetToken, error) {
	queryContext, cancel := context.WithTimeout(requestContext, store.timeout)
	defer cancel()

	filter := bson.D{{Key: "_id", Value: hash}}
	var token models.PasswordResetToken
	queryError := store.collection("password_reset_tokens").FindOne(queryContext, filter).Decode(&token)
	if errors.Is(queryError, mongo.ErrNoDocuments) {
		return models.PasswordResetToken{}, repositories.ErrNotFound
	}

	return token, queryError
}

/**
 * ConsumePasswordResetToken atomically marks an unconsumed, unexpired reset token
 * as used so concurrent replay attempts cannot reuse it.
 */
func (store *Store) ConsumePasswordResetToken(requestContext context.Context, hash string) error {
	queryContext, cancel := context.WithTimeout(requestContext, store.timeout)
	defer cancel()

	filter := bson.D{
		{Key: "_id", Value: hash},
		{Key: "used", Value: false},
		{Key: "expires_at", Value: bson.D{{Key: "$gt", Value: time.Now().UTC()}}},
	}
	update := bson.D{{Key: "$set", Value: bson.D{{Key: "used", Value: true}}}}

	result, updateError := store.collection("password_reset_tokens").UpdateOne(queryContext, filter, update)
	if updateError != nil {
		return updateError
	}

	if result.MatchedCount == 0 {
		return repositories.ErrNotFound
	}

	return nil
}
