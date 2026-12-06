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

/** ListTeamsByCompany returns all teams for companyID sorted ascending by _id. */
func (store *Store) ListTeamsByCompany(companyID int64) []models.Team {
	requestContext, cancel := store.queryContext()
	defer cancel()

	filter := bson.D{{Key: "company_id", Value: companyID}}
	findOptions := options.Find().SetSort(bson.D{{Key: "_id", Value: 1}})
	cursor, queryError := store.collection("teams").Find(requestContext, filter, findOptions)
	if queryError != nil {
		return make([]models.Team, 0)
	}

	defer cursor.Close(requestContext)

	result := make([]models.Team, 0)

	if decodeError := cursor.All(requestContext, &result); decodeError != nil {
		return make([]models.Team, 0)
	}

	return result
}

/** FindTeamByID retrieves a team document from MongoDB by its int64 _id. */
func (store *Store) FindTeamByID(teamID int64) (models.Team, error) {
	requestContext, cancel := store.queryContext()
	defer cancel()

	filter := bson.D{{Key: "_id", Value: teamID}}
	var team models.Team
	queryError := store.collection("teams").FindOne(requestContext, filter).Decode(&team)
	if errors.Is(queryError, mongo.ErrNoDocuments) {
		return models.Team{}, repositories.ErrNotFound
	}

	return team, queryError
}

/** CreateTeam inserts a new team document with an auto-incremented ID. */
func (store *Store) CreateTeam(team models.Team) (models.Team, error) {
	requestContext, cancel := store.queryContext()
	defer cancel()

	nextSequence, sequenceError := store.nextID(requestContext, "teams")
	if sequenceError != nil {
		return models.Team{}, sequenceError
	}

	now := time.Now().UTC()
	team.ID = nextSequence
	team.CreatedAt = now
	team.UpdatedAt = now

	if _, insertError := store.collection("teams").InsertOne(requestContext, team); insertError != nil {
		return models.Team{}, insertError
	}

	return team, nil
}

/** UpdateTeam updates mutable team fields and returns the updated document. */
func (store *Store) UpdateTeam(team models.Team) (models.Team, error) {
	requestContext, cancel := store.queryContext()
	defer cancel()

	filter := bson.D{{Key: "_id", Value: team.ID}}
	update := bson.D{{Key: "$set", Value: bson.D{
		{Key: "name", Value: team.Name},
		{Key: "icon", Value: team.Icon},
		{Key: "updated_at", Value: time.Now().UTC()},
	}}}
	updateOptions := options.FindOneAndUpdate().SetReturnDocument(options.After)

	var updated models.Team
	updateError := store.collection("teams").FindOneAndUpdate(requestContext, filter, update, updateOptions).Decode(&updated)
	if errors.Is(updateError, mongo.ErrNoDocuments) {
		return models.Team{}, repositories.ErrNotFound
	}

	return updated, updateError
}

/** DeleteTeam removes a team document by _id from MongoDB. */
func (store *Store) DeleteTeam(teamID int64) error {
	requestContext, cancel := store.queryContext()
	defer cancel()

	filter := bson.D{{Key: "_id", Value: teamID}}
	result, deleteError := store.collection("teams").DeleteOne(requestContext, filter)
	if deleteError != nil {
		return deleteError
	}

	if result.DeletedCount == 0 {
		return repositories.ErrNotFound
	}

	return nil
}
