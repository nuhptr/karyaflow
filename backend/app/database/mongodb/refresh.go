package mongodb

import (
	"context"
	"errors"

	"github.com/nuhptr/karyaflow/backend/app/models"
	"github.com/nuhptr/karyaflow/backend/app/repositories"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

var _ repositories.RefreshTokenRepository = (*Store)(nil)

/**
 * SaveRefreshToken inserts a hashed refresh token record with a bounded
 * parameterized query; duplicate digests surface as ErrConflict.
 */
func (store *Store) SaveRefreshToken(requestContext context.Context, token models.RefreshToken) error {
	queryContext, cancel := context.WithTimeout(requestContext, store.timeout)
	defer cancel()

	if _, insertError := store.collection("refresh_tokens").InsertOne(queryContext, token); insertError != nil {
		if mongo.IsDuplicateKeyError(insertError) {
			return repositories.ErrConflict
		}

		return insertError
	}

	return nil
}

/**
 * FindRefreshToken fetches a refresh token record by digest using a
 * parameterized BSON filter; missing records surface as ErrNotFound.
 */
func (store *Store) FindRefreshToken(requestContext context.Context, hash string) (models.RefreshToken, error) {
	queryContext, cancel := context.WithTimeout(requestContext, store.timeout)
	defer cancel()

	filter := bson.D{{Key: "_id", Value: hash}}
	var token models.RefreshToken
	queryError := store.collection("refresh_tokens").FindOne(queryContext, filter).Decode(&token)
	if errors.Is(queryError, mongo.ErrNoDocuments) {
		return models.RefreshToken{}, repositories.ErrNotFound
	}

	return token, queryError
}

/**
 * MarkRefreshTokenUsed consumes an unconsumed digest atomically so concurrent
 * reuse cannot be mistaken for a first rotation.
 */
func (store *Store) MarkRefreshTokenUsed(requestContext context.Context, hash string) error {
	queryContext, cancel := context.WithTimeout(requestContext, store.timeout)
	defer cancel()

	filter := bson.D{{Key: "_id", Value: hash}, {Key: "used", Value: false}}
	update := bson.D{{Key: "$set", Value: bson.D{{Key: "used", Value: true}}}}
	result, updateError := store.collection("refresh_tokens").UpdateOne(queryContext, filter, update)
	if updateError != nil {
		return updateError
	}

	if result.MatchedCount == 0 {
		return repositories.ErrNotFound
	}

	return nil
}

/** DeleteRefreshTokenFamily removes every token in a family via a parameterized BSON filter. */
func (store *Store) DeleteRefreshTokenFamily(requestContext context.Context, familyID string) error {
	queryContext, cancel := context.WithTimeout(requestContext, store.timeout)
	defer cancel()

	filter := bson.D{{Key: "family_id", Value: familyID}}
	_, deleteError := store.collection("refresh_tokens").DeleteMany(queryContext, filter)

	return deleteError
}
