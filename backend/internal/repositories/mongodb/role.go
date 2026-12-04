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

/** ListRolesByCompany returns all roles for companyID sorted ascending by _id. */
func (store *Store) ListRolesByCompany(companyID int64) []models.Role {
	ctx, cancel := store.queryContext()
	defer cancel()

	filter := bson.D{{Key: "company_id", Value: companyID}}
	findOpts := options.Find().SetSort(bson.D{{Key: "_id", Value: 1}})
	cursor, err := store.collection("roles").Find(ctx, filter, findOpts)
	if err != nil {
		return make([]models.Role, 0)
	}
	defer cursor.Close(ctx)

	result := make([]models.Role, 0)
	if err := cursor.All(ctx, &result); err != nil {
		return make([]models.Role, 0)
	}
	return result
}

/** FindRoleByID retrieves a role document from MongoDB by its int64 _id. */
func (store *Store) FindRoleByID(roleID int64) (models.Role, error) {
	ctx, cancel := store.queryContext()
	defer cancel()

	filter := bson.D{{Key: "_id", Value: roleID}}
	var role models.Role
	err := store.collection("roles").FindOne(ctx, filter).Decode(&role)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return models.Role{}, repositories.ErrNotFound
	}
	return role, err
}

/** CreateRole inserts a new role document with an auto-incremented ID. */
func (store *Store) CreateRole(role models.Role) (models.Role, error) {
	ctx, cancel := store.queryContext()
	defer cancel()

	nextSeq, err := store.nextID(ctx, "roles")
	if err != nil {
		return models.Role{}, err
	}
	now := time.Now().UTC()
	role.ID = nextSeq
	role.CreatedAt = now
	role.UpdatedAt = now

	if _, err := store.collection("roles").InsertOne(ctx, role); err != nil {
		return models.Role{}, err
	}
	return role, nil
}

/** UpdateRole updates mutable role fields and returns the updated document. */
func (store *Store) UpdateRole(role models.Role) (models.Role, error) {
	ctx, cancel := store.queryContext()
	defer cancel()

	filter := bson.D{{Key: "_id", Value: role.ID}}
	update := bson.D{{Key: "$set", Value: bson.D{
		{Key: "name", Value: role.Name},
		{Key: "updated_at", Value: time.Now().UTC()},
	}}}
	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)

	var updated models.Role
	err := store.collection("roles").FindOneAndUpdate(ctx, filter, update, opts).Decode(&updated)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return models.Role{}, repositories.ErrNotFound
	}
	return updated, err
}

/** DeleteRole removes a role document by _id from MongoDB. */
func (store *Store) DeleteRole(roleID int64) error {
	ctx, cancel := store.queryContext()
	defer cancel()

	filter := bson.D{{Key: "_id", Value: roleID}}
	res, err := store.collection("roles").DeleteOne(ctx, filter)
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return repositories.ErrNotFound
	}
	return nil
}
