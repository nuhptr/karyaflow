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

/** ListTeamsByCompany returns all teams for companyID sorted ascending by _id. */
func (store *Store) ListTeamsByCompany(companyID int64) []models.Team {
	ctx, cancel := store.queryContext()
	defer cancel()

	filter := bson.D{{Key: "company_id", Value: companyID}}
	findOpts := options.Find().SetSort(bson.D{{Key: "_id", Value: 1}})
	cursor, err := store.collection("teams").Find(ctx, filter, findOpts)
	if err != nil {
		return make([]models.Team, 0)
	}
	defer cursor.Close(ctx)

	result := make([]models.Team, 0)
	if err := cursor.All(ctx, &result); err != nil {
		return make([]models.Team, 0)
	}
	return result
}

/** FindTeamByID retrieves a team document from MongoDB by its int64 _id. */
func (store *Store) FindTeamByID(teamID int64) (models.Team, error) {
	ctx, cancel := store.queryContext()
	defer cancel()

	filter := bson.D{{Key: "_id", Value: teamID}}
	var team models.Team
	err := store.collection("teams").FindOne(ctx, filter).Decode(&team)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return models.Team{}, repositories.ErrNotFound
	}
	return team, err
}

/** CreateTeam inserts a new team document with an auto-incremented ID. */
func (store *Store) CreateTeam(team models.Team) (models.Team, error) {
	ctx, cancel := store.queryContext()
	defer cancel()

	nextSeq, err := store.nextID(ctx, "teams")
	if err != nil {
		return models.Team{}, err
	}
	now := time.Now().UTC()
	team.ID = nextSeq
	team.CreatedAt = now
	team.UpdatedAt = now

	if _, err := store.collection("teams").InsertOne(ctx, team); err != nil {
		return models.Team{}, err
	}
	return team, nil
}

/** UpdateTeam updates mutable team fields and returns the updated document. */
func (store *Store) UpdateTeam(team models.Team) (models.Team, error) {
	ctx, cancel := store.queryContext()
	defer cancel()

	filter := bson.D{{Key: "_id", Value: team.ID}}
	update := bson.D{{Key: "$set", Value: bson.D{
		{Key: "name", Value: team.Name},
		{Key: "icon", Value: team.Icon},
		{Key: "updated_at", Value: time.Now().UTC()},
	}}}
	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)

	var updated models.Team
	err := store.collection("teams").FindOneAndUpdate(ctx, filter, update, opts).Decode(&updated)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return models.Team{}, repositories.ErrNotFound
	}
	return updated, err
}

/** DeleteTeam removes a team document by _id from MongoDB. */
func (store *Store) DeleteTeam(teamID int64) error {
	ctx, cancel := store.queryContext()
	defer cancel()

	filter := bson.D{{Key: "_id", Value: teamID}}
	res, err := store.collection("teams").DeleteOne(ctx, filter)
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return repositories.ErrNotFound
	}
	return nil
}
