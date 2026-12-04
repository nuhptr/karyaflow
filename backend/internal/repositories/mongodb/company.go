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

/** ListCompaniesByOwner returns all companies owned by ownerID ordered by _id. */
func (store *Store) ListCompaniesByOwner(ownerID int64) []models.Company {
	ctx, cancel := store.queryContext()
	defer cancel()

	filter := bson.D{{Key: "owner_id", Value: ownerID}}
	findOpts := options.Find().SetSort(bson.D{{Key: "_id", Value: 1}})
	cursor, err := store.collection("companies").Find(ctx, filter, findOpts)
	if err != nil {
		return make([]models.Company, 0)
	}
	defer cursor.Close(ctx)

	result := make([]models.Company, 0)
	if err := cursor.All(ctx, &result); err != nil {
		return make([]models.Company, 0)
	}
	return result
}

/** FindCompanyByID retrieves a company document from MongoDB by int64 _id. */
func (store *Store) FindCompanyByID(companyID int64) (models.Company, error) {
	ctx, cancel := store.queryContext()
	defer cancel()

	filter := bson.D{{Key: "_id", Value: companyID}}
	var company models.Company
	err := store.collection("companies").FindOne(ctx, filter).Decode(&company)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return models.Company{}, repositories.ErrNotFound
	}
	return company, err
}

/** CreateCompany inserts a new company document with an auto-incremented ID. */
func (store *Store) CreateCompany(company models.Company) (models.Company, error) {
	ctx, cancel := store.queryContext()
	defer cancel()

	nextSeq, err := store.nextID(ctx, "companies")
	if err != nil {
		return models.Company{}, err
	}
	now := time.Now().UTC()
	company.ID = nextSeq
	company.CreatedAt = now
	company.UpdatedAt = now

	if _, err := store.collection("companies").InsertOne(ctx, company); err != nil {
		return models.Company{}, err
	}
	return company, nil
}

/** UpdateCompany updates mutable company fields and returns the updated document. */
func (store *Store) UpdateCompany(company models.Company) (models.Company, error) {
	ctx, cancel := store.queryContext()
	defer cancel()

	filter := bson.D{{Key: "_id", Value: company.ID}}
	update := bson.D{{Key: "$set", Value: bson.D{
		{Key: "name", Value: company.Name},
		{Key: "logo", Value: company.Logo},
		{Key: "updated_at", Value: time.Now().UTC()},
	}}}
	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)

	var updated models.Company
	err := store.collection("companies").FindOneAndUpdate(ctx, filter, update, opts).Decode(&updated)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return models.Company{}, repositories.ErrNotFound
	}
	return updated, err
}

/** DeleteCompany removes a company document by _id from MongoDB. */
func (store *Store) DeleteCompany(companyID int64) error {
	ctx, cancel := store.queryContext()
	defer cancel()

	filter := bson.D{{Key: "_id", Value: companyID}}
	res, err := store.collection("companies").DeleteOne(ctx, filter)
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return repositories.ErrNotFound
	}
	return nil
}
