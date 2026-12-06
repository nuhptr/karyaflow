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

/** ListRolesByCompany returns all roles for companyID sorted ascending by _id. */
func (store *Store) ListRolesByCompany(companyID int64) []models.Role {
	requestContext, cancel := store.queryContext()
	defer cancel()

	filter := bson.D{{Key: "company_id", Value: companyID}}
	findOptions := options.Find().SetSort(bson.D{{Key: "_id", Value: 1}})
	cursor, queryError := store.collection("roles").Find(requestContext, filter, findOptions)
	if queryError != nil {
		return make([]models.Role, 0)
	}

	defer cursor.Close(requestContext)

	result := make([]models.Role, 0)

	if decodeError := cursor.All(requestContext, &result); decodeError != nil {
		return make([]models.Role, 0)
	}

	return result
}

/** FindRoleByID retrieves a role document from MongoDB by its int64 _id. */
func (store *Store) FindRoleByID(roleID int64) (models.Role, error) {
	requestContext, cancel := store.queryContext()
	defer cancel()

	filter := bson.D{{Key: "_id", Value: roleID}}
	var role models.Role
	queryError := store.collection("roles").FindOne(requestContext, filter).Decode(&role)
	if errors.Is(queryError, mongo.ErrNoDocuments) {
		return models.Role{}, repositories.ErrNotFound
	}

	return role, queryError
}

/** CreateRole inserts a new role document with an auto-incremented ID. */
func (store *Store) CreateRole(role models.Role) (models.Role, error) {
	requestContext, cancel := store.queryContext()
	defer cancel()

	nextSequence, sequenceError := store.nextID(requestContext, "roles")
	if sequenceError != nil {
		return models.Role{}, sequenceError
	}

	now := time.Now().UTC()
	role.ID = nextSequence
	role.CreatedAt = now
	role.UpdatedAt = now

	if _, insertError := store.collection("roles").InsertOne(requestContext, role); insertError != nil {
		return models.Role{}, insertError
	}

	return role, nil
}

/** UpdateRole updates mutable role fields and returns the updated document. */
func (store *Store) UpdateRole(role models.Role) (models.Role, error) {
	requestContext, cancel := store.queryContext()
	defer cancel()

	filter := bson.D{{Key: "_id", Value: role.ID}}
	update := bson.D{{Key: "$set", Value: bson.D{
		{Key: "name", Value: role.Name},
		{Key: "updated_at", Value: time.Now().UTC()},
	}}}
	updateOptions := options.FindOneAndUpdate().SetReturnDocument(options.After)

	var updated models.Role
	updateError := store.collection("roles").FindOneAndUpdate(requestContext, filter, update, updateOptions).Decode(&updated)
	if errors.Is(updateError, mongo.ErrNoDocuments) {
		return models.Role{}, repositories.ErrNotFound
	}

	return updated, updateError
}

/** DeleteRole removes a role document by _id from MongoDB. */
func (store *Store) DeleteRole(roleID int64) error {
	requestContext, cancel := store.queryContext()
	defer cancel()

	filter := bson.D{{Key: "_id", Value: roleID}}
	result, deleteError := store.collection("roles").DeleteOne(requestContext, filter)
	if deleteError != nil {
		return deleteError
	}

	if result.DeletedCount == 0 {
		return repositories.ErrNotFound
	}

	return nil
}
