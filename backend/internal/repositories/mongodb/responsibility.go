package mongodb

import (
	"errors"
	"time"

	"github.com/nuhptr/karyaflow/backend/internal/models"
	"github.com/nuhptr/karyaflow/backend/internal/repositories"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

/** ListResponsibilitiesByRole returns all duties for roleID sorted by _id. */
func (store *Store) ListResponsibilitiesByRole(roleID int64) []models.Responsibility {
	ctx, cancel := store.queryContext()
	defer cancel()

	filter := bson.D{{Key: "role_id", Value: roleID}}
	findOpts := options.Find().SetSort(bson.D{{Key: "_id", Value: 1}})
	cursor, err := store.collection("responsibilities").Find(ctx, filter, findOpts)
	if err != nil {
		return make([]models.Responsibility, 0)
	}
	defer cursor.Close(ctx)

	result := make([]models.Responsibility, 0)
	if err := cursor.All(ctx, &result); err != nil {
		return make([]models.Responsibility, 0)
	}
	return result
}

/** FindResponsibilityByID retrieves a responsibility document by int64 _id. */
func (store *Store) FindResponsibilityByID(respID int64) (models.Responsibility, error) {
	ctx, cancel := store.queryContext()
	defer cancel()

	filter := bson.D{{Key: "_id", Value: respID}}
	var resp models.Responsibility
	err := store.collection("responsibilities").FindOne(ctx, filter).Decode(&resp)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return models.Responsibility{}, repositories.ErrNotFound
	}
	return resp, err
}

/** CreateResponsibility inserts a new responsibility document for a role. */
func (store *Store) CreateResponsibility(resp models.Responsibility) (models.Responsibility, error) {
	ctx, cancel := store.queryContext()
	defer cancel()

	nextSeq, err := store.nextID(ctx, "responsibilities")
	if err != nil {
		return models.Responsibility{}, err
	}
	resp.ID = nextSeq
	resp.CreatedAt = time.Now().UTC()

	if _, err := store.collection("responsibilities").InsertOne(ctx, resp); err != nil {
		return models.Responsibility{}, err
	}
	return resp, nil
}

/** DeleteResponsibility removes a responsibility document by _id from MongoDB. */
func (store *Store) DeleteResponsibility(respID int64) error {
	ctx, cancel := store.queryContext()
	defer cancel()

	filter := bson.D{{Key: "_id", Value: respID}}
	res, err := store.collection("responsibilities").DeleteOne(ctx, filter)
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return repositories.ErrNotFound
	}
	return nil
}
