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

/** ListEmployeesByCompany returns all employees in companyID ordered by _id. */
func (store *Store) ListEmployeesByCompany(companyID int64) []models.Employee {
	ctx, cancel := store.queryContext()
	defer cancel()

	filter := bson.D{{Key: "company_id", Value: companyID}}
	findOpts := options.Find().SetSort(bson.D{{Key: "_id", Value: 1}})
	cursor, err := store.collection("employees").Find(ctx, filter, findOpts)
	if err != nil {
		return make([]models.Employee, 0)
	}
	defer cursor.Close(ctx)

	result := make([]models.Employee, 0)
	if err := cursor.All(ctx, &result); err != nil {
		return make([]models.Employee, 0)
	}
	return result
}

/** FindEmployeeByID retrieves an employee document from MongoDB by int64 _id. */
func (store *Store) FindEmployeeByID(empID int64) (models.Employee, error) {
	ctx, cancel := store.queryContext()
	defer cancel()

	filter := bson.D{{Key: "_id", Value: empID}}
	var employee models.Employee
	err := store.collection("employees").FindOne(ctx, filter).Decode(&employee)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return models.Employee{}, repositories.ErrNotFound
	}
	return employee, err
}

/** CreateEmployee inserts a new employee document with an auto-incremented ID. */
func (store *Store) CreateEmployee(employee models.Employee) (models.Employee, error) {
	ctx, cancel := store.queryContext()
	defer cancel()

	nextSeq, err := store.nextID(ctx, "employees")
	if err != nil {
		return models.Employee{}, err
	}
	now := time.Now().UTC()
	employee.ID = nextSeq
	employee.CreatedAt = now
	employee.UpdatedAt = now
	if _, err := store.collection("employees").InsertOne(ctx, employee); err != nil {
		return models.Employee{}, err
	}
	return employee, nil
}

/** UpdateEmployee updates mutable employee fields and returns the updated document. */
func (store *Store) UpdateEmployee(employee models.Employee) (models.Employee, error) {
	ctx, cancel := store.queryContext()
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
	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)

	var updated models.Employee
	err := store.collection("employees").FindOneAndUpdate(ctx, filter, update, opts).Decode(&updated)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return models.Employee{}, repositories.ErrNotFound
	}
	return updated, err
}

/** DeleteEmployee removes an employee document by _id from MongoDB. */
func (store *Store) DeleteEmployee(empID int64) error {
	ctx, cancel := store.queryContext()
	defer cancel()

	filter := bson.D{{Key: "_id", Value: empID}}
	res, err := store.collection("employees").DeleteOne(ctx, filter)
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return repositories.ErrNotFound
	}
	return nil
}
