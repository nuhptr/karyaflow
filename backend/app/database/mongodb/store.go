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

/** counterDocument tracks atomic int64 sequences per MongoDB collection. */
type counterDocument struct {
	ID       string `bson:"_id"`
	Sequence int64  `bson:"seq"`
}

/**
 * Store implements all Karyaflow repository interfaces backed by MongoDB Atlas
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
func NewStore(requestContext context.Context, uri, databaseName string) (*Store, error) {
	clientOptions := options.Client().ApplyURI(uri)
	client, connectError := mongo.Connect(clientOptions)
	if connectError != nil {
		return nil, fmt.Errorf("connect mongo: %w", connectError)
	}

	if pingError := client.Ping(requestContext, readpref.Primary()); pingError != nil {
		_ = client.Disconnect(requestContext)

		return nil, fmt.Errorf("ping mongo: %w", pingError)
	}

	store := &Store{
		client:   client,
		database: client.Database(databaseName),
		timeout:  defaultQueryTimeout,
	}

	if indexError := store.ensureIndexes(requestContext); indexError != nil {
		_ = client.Disconnect(requestContext)

		return nil, fmt.Errorf("ensure mongo indexes: %w", indexError)
	}

	return store, nil
}

/** Close gracefully disconnects the underlying MongoDB client during shutdown. */
func (store *Store) Close(requestContext context.Context) error {
	return store.client.Disconnect(requestContext)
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
func (store *Store) ensureIndexes(requestContext context.Context) error {
	indexModels := []mongo.IndexModel{
		{Keys: bson.D{{Key: "email", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "expires_at", Value: 1}}, Options: options.Index().SetExpireAfterSeconds(0)},
		{Keys: bson.D{{Key: "expires_at", Value: 1}}, Options: options.Index().SetExpireAfterSeconds(0)},
	}

	collections := []string{"users", "token_denylist", "refresh_tokens"}

	for position, collection := range collections {
		if _, indexError := store.collection(collection).Indexes().CreateOne(requestContext, indexModels[position]); indexError != nil {
			return indexError
		}
	}

	return nil
}

/**
 * nextID atomically increments and returns an int64 sequence value for
 * the given collection name using the counters collection.
 */
func (store *Store) nextID(requestContext context.Context, counterName string) (int64, error) {
	filter := bson.D{{Key: "_id", Value: counterName}}
	update := bson.D{{Key: "$inc", Value: bson.D{{Key: "seq", Value: int64(1)}}}}
	updateOptions := options.FindOneAndUpdate().
		SetUpsert(true).
		SetReturnDocument(options.After)

	var document counterDocument
	decodeError := store.collection("counters").FindOneAndUpdate(requestContext, filter, update, updateOptions).Decode(&document)
	if decodeError != nil {
		return 0, decodeError
	}

	return document.Sequence, nil
}
