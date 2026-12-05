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

/** revokedDoc is the persisted denylist record keyed by the token digest. */
type revokedDoc struct {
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
func (denylist *TokenDenylistStore) Revoke(ctx context.Context, token string, expiresAt time.Time) error {
	queryCtx, cancel := context.WithTimeout(ctx, denylist.store.timeout)
	defer cancel()

	doc := revokedDoc{Hash: security.HashToken(token), ExpiresAt: expiresAt}
	filter := bson.D{{Key: "_id", Value: doc.Hash}}
	update := bson.D{{Key: "$set", Value: bson.D{{Key: "expires_at", Value: doc.ExpiresAt}}}}
	_, err := denylist.store.collection("token_denylist").UpdateOne(queryCtx, filter, update, options.UpdateOne().SetUpsert(true))
	return err
}

/** IsRevoked checks the token digest denylist and ignores TTL-expired records. */
func (denylist *TokenDenylistStore) IsRevoked(ctx context.Context, token string) (bool, error) {
	queryCtx, cancel := context.WithTimeout(ctx, denylist.store.timeout)
	defer cancel()

	filter := bson.D{{Key: "_id", Value: security.HashToken(token)}}
	var doc revokedDoc
	err := denylist.store.collection("token_denylist").FindOne(queryCtx, filter).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return time.Now().UTC().Before(doc.ExpiresAt), nil
}
