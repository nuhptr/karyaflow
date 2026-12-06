package mongodb

import (
	"context"
	"errors"
	"time"

	"github.com/nuhptr/karyaflow/backend/app/services/security"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

/** revokedDocument is the persisted denylist record keyed by the token digest. */
type revokedDocument struct {
	Hash      string    `bson:"_id"`
	ExpiresAt time.Time `bson:"expires_at"`
}

/**
 * TokenDenylistStore persists revoked access token digests in MongoDB so a
 * logout remains effective after the API process restarts.
 */
type TokenDenylistStore struct {
	store *Store
}

/** NewTokenDenylistStore adapts a MongoDB Store to security.TokenDenylist (DIP). */
func NewTokenDenylistStore(store *Store) *TokenDenylistStore {
	return &TokenDenylistStore{store: store}
}

var _ security.TokenDenylist = (*TokenDenylistStore)(nil)

/** Revoke upserts the token digest with a TTL expiry using a bounded parameterized query. */
func (denylist *TokenDenylistStore) Revoke(requestContext context.Context, token string, expiresAt time.Time) error {
	queryContext, cancel := context.WithTimeout(requestContext, denylist.store.timeout)
	defer cancel()

	document := revokedDocument{Hash: security.HashToken(token), ExpiresAt: expiresAt}
	filter := bson.D{{Key: "_id", Value: document.Hash}}
	update := bson.D{{Key: "$set", Value: bson.D{{Key: "expires_at", Value: document.ExpiresAt}}}}
	_, updateError := denylist.store.collection("token_denylist").UpdateOne(queryContext, filter, update, options.UpdateOne().SetUpsert(true))

	return updateError
}

/** IsRevoked checks the token digest denylist and ignores TTL-expired records. */
func (denylist *TokenDenylistStore) IsRevoked(requestContext context.Context, token string) (bool, error) {
	queryContext, cancel := context.WithTimeout(requestContext, denylist.store.timeout)
	defer cancel()

	filter := bson.D{{Key: "_id", Value: security.HashToken(token)}}
	var document revokedDocument
	queryError := denylist.store.collection("token_denylist").FindOne(queryContext, filter).Decode(&document)
	if errors.Is(queryError, mongo.ErrNoDocuments) {
		return false, nil
	}

	if queryError != nil {
		return false, queryError
	}

	return time.Now().UTC().Before(document.ExpiresAt), nil
}
