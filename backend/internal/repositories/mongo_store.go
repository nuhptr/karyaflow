package repositories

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

type counterDoc struct {
	ID  string `bson:"_id"`
	Seq int64  `bson:"seq"`
}

/**
 * MongoStore implements all KaryaFlow repository interfaces backed by
 * MongoDB Atlas using parameterized BSON filters and atomic ID sequences.
 */
type MongoStore struct {
	client   *mongo.Client
	database *mongo.Database
	timeout  time.Duration
}

/**
 * NewMongoStore connects to MongoDB Atlas, verifies connectivity with a ping,
 * and ensures required unique indexes exist before returning the store.
 */
func NewMongoStore(ctx context.Context, uri, dbName string) (*MongoStore, error) {
	clientOpts := options.Client().ApplyURI(uri)
	client, err := mongo.Connect(clientOpts)
	if err != nil {
		return nil, fmt.Errorf("connect mongo: %w", err)
	}
	if err := client.Ping(ctx, readpref.Primary()); err != nil {
		_ = client.Disconnect(ctx)
		return nil, fmt.Errorf("ping mongo: %w", err)
	}

	store := &MongoStore{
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

/**
 * Close gracefully disconnects the underlying MongoDB client during shutdown.
 */
func (store *MongoStore) Close(ctx context.Context) error {
	return store.client.Disconnect(ctx)
}

/**
 * queryContext creates a bounded timeout context for individual DB operations.
 */
func (store *MongoStore) queryContext() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), store.timeout)
}

/**
 * collection returns a handle to the named MongoDB collection.
 */
func (store *MongoStore) collection(name string) *mongo.Collection {
	return store.database.Collection(name)
}

/**
 * ensureIndexes creates a unique index on users.email to prevent duplicate accounts.
 */
func (store *MongoStore) ensureIndexes(ctx context.Context) error {
	emailIndex := mongo.IndexModel{
		Keys:    bson.D{{Key: "email", Value: 1}},
		Options: options.Index().SetUnique(true),
	}
	_, err := store.collection("users").Indexes().CreateOne(ctx, emailIndex)
	return err
}

/**
 * nextID atomically increments and returns an int64 sequence value for
 * the given collection name using the counters collection.
 */
func (store *MongoStore) nextID(ctx context.Context, counterName string) (int64, error) {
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
