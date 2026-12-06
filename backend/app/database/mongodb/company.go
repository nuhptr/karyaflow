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

/** ListCompaniesByOwner returns all companies owned by ownerID ordered by _id. */
func (store *Store) ListCompaniesByOwner(ownerID int64) []models.Company {
	requestContext, cancel := store.queryContext()
	defer cancel()

	filter := bson.D{{Key: "owner_id", Value: ownerID}}
	findOptions := options.Find().SetSort(bson.D{{Key: "_id", Value: 1}})
	cursor, queryError := store.collection("companies").Find(requestContext, filter, findOptions)
	if queryError != nil {
		return make([]models.Company, 0)
	}

	defer cursor.Close(requestContext)

	result := make([]models.Company, 0)

	if decodeError := cursor.All(requestContext, &result); decodeError != nil {
		return make([]models.Company, 0)
	}

	return result
}

/** FindCompanyByID retrieves a company document from MongoDB by int64 _id. */
func (store *Store) FindCompanyByID(companyID int64) (models.Company, error) {
	requestContext, cancel := store.queryContext()
	defer cancel()

	filter := bson.D{{Key: "_id", Value: companyID}}
	var company models.Company
	queryError := store.collection("companies").FindOne(requestContext, filter).Decode(&company)
	if errors.Is(queryError, mongo.ErrNoDocuments) {
		return models.Company{}, repositories.ErrNotFound
	}

	return company, queryError
}

/** CreateCompany inserts a new company document with an auto-incremented ID. */
func (store *Store) CreateCompany(company models.Company) (models.Company, error) {
	requestContext, cancel := store.queryContext()
	defer cancel()

	nextSequence, sequenceError := store.nextID(requestContext, "companies")
	if sequenceError != nil {
		return models.Company{}, sequenceError
	}

	now := time.Now().UTC()
	company.ID = nextSequence
	company.CreatedAt = now
	company.UpdatedAt = now

	if _, insertError := store.collection("companies").InsertOne(requestContext, company); insertError != nil {
		return models.Company{}, insertError
	}

	return company, nil
}

/** UpdateCompany updates mutable company fields and returns the updated document. */
func (store *Store) UpdateCompany(company models.Company) (models.Company, error) {
	requestContext, cancel := store.queryContext()
	defer cancel()

	filter := bson.D{{Key: "_id", Value: company.ID}}
	update := bson.D{{Key: "$set", Value: bson.D{
		{Key: "name", Value: company.Name},
		{Key: "logo", Value: company.Logo},
		{Key: "updated_at", Value: time.Now().UTC()},
	}}}
	updateOptions := options.FindOneAndUpdate().SetReturnDocument(options.After)

	var updated models.Company
	updateError := store.collection("companies").FindOneAndUpdate(requestContext, filter, update, updateOptions).Decode(&updated)
	if errors.Is(updateError, mongo.ErrNoDocuments) {
		return models.Company{}, repositories.ErrNotFound
	}

	return updated, updateError
}

/** DeleteCompany removes a company document by _id from MongoDB. */
func (store *Store) DeleteCompany(companyID int64) error {
	requestContext, cancel := store.queryContext()
	defer cancel()

	filter := bson.D{{Key: "_id", Value: companyID}}
	result, deleteError := store.collection("companies").DeleteOne(requestContext, filter)
	if deleteError != nil {
		return deleteError
	}

	if result.DeletedCount == 0 {
		return repositories.ErrNotFound
	}

	return nil
}
