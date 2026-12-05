package mongodb

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

const defaultQueryTimeout = 10 * time.Second

/** counterDoc tracks atomic int64 sequences per MongoDB collection. */
type counterDoc struct {
	ID  string `bson:"_id"`
	Seq int64  `bson:"seq"`
}

/**
 * Store implements all KaryaFlow repository interfaces backed by MongoDB Atlas
 * using parameterized BSON filters and atomic ID sequences.
 */
type Store struct {
	client   *mongo.Client
	database *mongo.Database
	timeout  time.Duration
}

/**
 * NewStore connects to MongoDB Atlas, verifies connectivity with a ping,
 * and ensures required unique indexes exist before returning the store.
 */
func NewStore(ctx context.Context, uri, dbName string) (*Store, error) {
	clientOpts := options.Client().ApplyURI(uri)
	client, err := mongo.Connect(clientOpts)
	if err != nil {
		return nil, fmt.Errorf("connect mongo: %w", err)
	}
	if err := client.Ping(ctx, readpref.Primary()); err != nil {
		_ = client.Disconnect(ctx)
		return nil, fmt.Errorf("ping mongo: %w", err)
	}

	store := &Store{
		client:   client,
		database: client.Database(dbName),
		timeout:  defaultQueryTimeout,
	}
	if err := store.ensureIndexes(ctx); err != nil {
		_ = client.Disconnect(ctx)
		return nil, fmt.Errorf("ensure mongo indexes: %w", err)
	}
	return store, nil
}

/** Close gracefully disconnects the underlying MongoDB client during shutdown. */
func (store *Store) Close(ctx context.Context) error {
	return store.client.Disconnect(ctx)
}

/** queryContext creates a bounded timeout context for individual DB operations. */
func (store *Store) queryContext() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), store.timeout)
}

/** collection returns a handle to the named MongoDB collection. */
func (store *Store) collection(name string) *mongo.Collection {
	return store.database.Collection(name)
}

/** ensureIndexes creates the unique email index and TTL indexes for token expiry cleanup. */
func (store *Store) ensureIndexes(ctx context.Context) error {
	indexModels := []mongo.IndexModel{
		{Keys: bson.D{{Key: "email", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "expires_at", Value: 1}}, Options: options.Index().SetExpireAfterSeconds(0)},
		{Keys: bson.D{{Key: "expires_at", Value: 1}}, Options: options.Index().SetExpireAfterSeconds(0)},
	}
	collections := []string{"users", "token_denylist", "refresh_tokens"}
	for position, collection := range collections {
		if _, err := store.collection(collection).Indexes().CreateOne(ctx, indexModels[position]); err != nil {
			return err
		}
	}
	return nil
}

/**
 * nextID atomically increments and returns an int64 sequence value for
 * the given collection name using the counters collection.
 */
func (store *Store) nextID(ctx context.Context, counterName string) (int64, error) {
	filter := bson.D{{Key: "_id", Value: counterName}}
	update := bson.D{{Key: "$inc", Value: bson.D{{Key: "seq", Value: int64(1)}}}}
	opts := options.FindOneAndUpdate().
		SetUpsert(true).
		SetReturnDocument(options.After)

	var doc counterDoc
	err := store.collection("counters").FindOneAndUpdate(ctx, filter, update, opts).Decode(&doc)
	if err != nil {
		return 0, err
	}
	return doc.Seq, nil
}
