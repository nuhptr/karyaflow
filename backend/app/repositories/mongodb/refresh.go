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
func (store *Store) SaveRefreshToken(ctx context.Context, token models.RefreshToken) error {
	queryCtx, cancel := context.WithTimeout(ctx, store.timeout)
	defer cancel()

	if _, err := store.collection("refresh_tokens").InsertOne(queryCtx, token); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return repositories.ErrConflict
		}
		return err
	}
	return nil
}

/**
 * FindRefreshToken fetches a refresh token record by digest using a
 * parameterized BSON filter; missing records surface as ErrNotFound.
 */
func (store *Store) FindRefreshToken(ctx context.Context, hash string) (models.RefreshToken, error) {
	queryCtx, cancel := context.WithTimeout(ctx, store.timeout)
	defer cancel()

	filter := bson.D{{Key: "_id", Value: hash}}
	var token models.RefreshToken
	err := store.collection("refresh_tokens").FindOne(queryCtx, filter).Decode(&token)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return models.RefreshToken{}, repositories.ErrNotFound
	}
	return token, err
}

/**
 * MarkRefreshTokenUsed consumes an unconsumed digest atomically so concurrent
 * reuse cannot be mistaken for a first rotation.
 */
func (store *Store) MarkRefreshTokenUsed(ctx context.Context, hash string) error {
	queryCtx, cancel := context.WithTimeout(ctx, store.timeout)
	defer cancel()

	filter := bson.D{{Key: "_id", Value: hash}, {Key: "used", Value: false}}
	update := bson.D{{Key: "$set", Value: bson.D{{Key: "used", Value: true}}}}
	result, err := store.collection("refresh_tokens").UpdateOne(queryCtx, filter, update)
	if err != nil {
		return err
	}
	if result.MatchedCount == 0 {
		return repositories.ErrNotFound
	}
	return nil
}

/** DeleteRefreshTokenFamily removes every token in a family via a parameterized BSON filter. */
func (store *Store) DeleteRefreshTokenFamily(ctx context.Context, familyID string) error {
	queryCtx, cancel := context.WithTimeout(ctx, store.timeout)
	defer cancel()

	filter := bson.D{{Key: "family_id", Value: familyID}}
	_, err := store.collection("refresh_tokens").DeleteMany(queryCtx, filter)
	return err
}
