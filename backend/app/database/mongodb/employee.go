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

/** ListEmployeesByCompany returns all employees in companyID ordered by _id. */
func (store *Store) ListEmployeesByCompany(companyID int64) []models.Employee {
	requestContext, cancel := store.queryContext()
	defer cancel()

	filter := bson.D{{Key: "company_id", Value: companyID}}
	findOptions := options.Find().SetSort(bson.D{{Key: "_id", Value: 1}})
	cursor, queryError := store.collection("employees").Find(requestContext, filter, findOptions)
	if queryError != nil {
		return make([]models.Employee, 0)
	}

	defer cursor.Close(requestContext)

	result := make([]models.Employee, 0)

	if decodeError := cursor.All(requestContext, &result); decodeError != nil {
		return make([]models.Employee, 0)
	}

	return result
}

/** FindEmployeeByID retrieves an employee document from MongoDB by int64 _id. */
func (store *Store) FindEmployeeByID(employeeID int64) (models.Employee, error) {
	requestContext, cancel := store.queryContext()
	defer cancel()

	filter := bson.D{{Key: "_id", Value: employeeID}}
	var employee models.Employee
	queryError := store.collection("employees").FindOne(requestContext, filter).Decode(&employee)
	if errors.Is(queryError, mongo.ErrNoDocuments) {
		return models.Employee{}, repositories.ErrNotFound
	}

	return employee, queryError
}

/** CreateEmployee inserts a new employee document with an auto-incremented ID. */
func (store *Store) CreateEmployee(employee models.Employee) (models.Employee, error) {
	requestContext, cancel := store.queryContext()
	defer cancel()

	nextSequence, sequenceError := store.nextID(requestContext, "employees")
	if sequenceError != nil {
		return models.Employee{}, sequenceError
	}

	now := time.Now().UTC()
	employee.ID = nextSequence
	employee.CreatedAt = now
	employee.UpdatedAt = now

	if _, insertError := store.collection("employees").InsertOne(requestContext, employee); insertError != nil {
		return models.Employee{}, insertError
	}

	return employee, nil
}

/** UpdateEmployee updates mutable employee fields and returns the updated document. */
func (store *Store) UpdateEmployee(employee models.Employee) (models.Employee, error) {
	requestContext, cancel := store.queryContext()
	defer cancel()

	filter := bson.D{{Key: "_id", Value: employee.ID}}
	update := bson.D{{Key: "$set", Value: bson.D{
		{Key: "team_id", Value: employee.TeamID},
		{Key: "role_id", Value: employee.RoleID},
		{Key: "name", Value: employee.Name},
		{Key: "email", Value: employee.Email},
		{Key: "gender", Value: employee.Gender},
		{Key: "age", Value: employee.Age},
		{Key: "phone", Value: employee.Phone},
		{Key: "photo", Value: employee.Photo},
		{Key: "verified", Value: employee.Verified},
		{Key: "updated_at", Value: time.Now().UTC()},
	}}}
	updateOptions := options.FindOneAndUpdate().SetReturnDocument(options.After)

	var updated models.Employee
	updateError := store.collection("employees").FindOneAndUpdate(requestContext, filter, update, updateOptions).Decode(&updated)
	if errors.Is(updateError, mongo.ErrNoDocuments) {
		return models.Employee{}, repositories.ErrNotFound
	}

	return updated, updateError
}

/** DeleteEmployee removes an employee document by _id from MongoDB. */
func (store *Store) DeleteEmployee(employeeID int64) error {
	requestContext, cancel := store.queryContext()
	defer cancel()

	filter := bson.D{{Key: "_id", Value: employeeID}}
	result, deleteError := store.collection("employees").DeleteOne(requestContext, filter)
	if deleteError != nil {
		return deleteError
	}

	if result.DeletedCount == 0 {
		return repositories.ErrNotFound
	}

	return nil
}
