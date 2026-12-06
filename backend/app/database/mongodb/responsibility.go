package mongodb

import (
	"errors"
	"time"

	"github.com/nuhptr/karyaflow/backend/app/models"
	"github.com/nuhptr/karyaflow/backend/app/repositories"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

/** ListResponsibilitiesByRole returns all duties for roleID sorted by _id. */
func (store *Store) ListResponsibilitiesByRole(roleID int64) []models.Responsibility {
	requestContext, cancel := store.queryContext()
	defer cancel()

	filter := bson.D{{Key: "role_id", Value: roleID}}
	findOptions := options.Find().SetSort(bson.D{{Key: "_id", Value: 1}})
	cursor, queryError := store.collection("responsibilities").Find(requestContext, filter, findOptions)
	if queryError != nil {
		return make([]models.Responsibility, 0)
	}

	defer cursor.Close(requestContext)

	result := make([]models.Responsibility, 0)

	if decodeError := cursor.All(requestContext, &result); decodeError != nil {
		return make([]models.Responsibility, 0)
	}

	return result
}

/** FindResponsibilityByID retrieves a responsibility document by int64 _id. */
func (store *Store) FindResponsibilityByID(responsibilityID int64) (models.Responsibility, error) {
	requestContext, cancel := store.queryContext()
	defer cancel()

	filter := bson.D{{Key: "_id", Value: responsibilityID}}
	var responsibility models.Responsibility
	queryError := store.collection("responsibilities").FindOne(requestContext, filter).Decode(&responsibility)
	if errors.Is(queryError, mongo.ErrNoDocuments) {
		return models.Responsibility{}, repositories.ErrNotFound
	}

	return responsibility, queryError
}

/** CreateResponsibility inserts a new responsibility document for a role. */
func (store *Store) CreateResponsibility(responsibility models.Responsibility) (models.Responsibility, error) {
	requestContext, cancel := store.queryContext()
	defer cancel()

	nextSequence, sequenceError := store.nextID(requestContext, "responsibilities")
	if sequenceError != nil {
		return models.Responsibility{}, sequenceError
	}

	responsibility.ID = nextSequence
	responsibility.CreatedAt = time.Now().UTC()

	if _, insertError := store.collection("responsibilities").InsertOne(requestContext, responsibility); insertError != nil {
		return models.Responsibility{}, insertError
	}

	return responsibility, nil
}

/** DeleteResponsibility removes a responsibility document by _id from MongoDB. */
func (store *Store) DeleteResponsibility(responsibilityID int64) error {
	requestContext, cancel := store.queryContext()
	defer cancel()

	filter := bson.D{{Key: "_id", Value: responsibilityID}}
	result, deleteError := store.collection("responsibilities").DeleteOne(requestContext, filter)
	if deleteError != nil {
		return deleteError
	}

	if result.DeletedCount == 0 {
		return repositories.ErrNotFound
	}

	return nil
}
