package mongodb

import (
	"errors"
	"strings"
	"time"

	"github.com/nuhptr/karyaflow/backend/app/models"
	"github.com/nuhptr/karyaflow/backend/app/repositories"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

/**
 * CreateUser inserts a new user document in MongoDB after generating a
 * sequence ID and normalizing the email address.
 */
func (store *Store) CreateUser(user models.User) (models.User, error) {
	requestContext, cancel := store.queryContext()
	defer cancel()

	nextSequence, sequenceError := store.nextID(requestContext, "users")
	if sequenceError != nil {
		return models.User{}, sequenceError
	}

	now := time.Now().UTC()
	user.ID = nextSequence
	user.Email = strings.ToLower(strings.TrimSpace(user.Email))
	user.CreatedAt = now
	user.UpdatedAt = now

	if _, insertError := store.collection("users").InsertOne(requestContext, user); insertError != nil {
		if mongo.IsDuplicateKeyError(insertError) {
			return models.User{}, repositories.ErrConflict
		}

		return models.User{}, insertError
	}

	return user, nil
}

/**
 * FindUserByEmail queries the users collection by normalized email address
 * using a parameterized BSON filter.
 */
func (store *Store) FindUserByEmail(email string) (models.User, error) {
	requestContext, cancel := store.queryContext()
	defer cancel()

	target := strings.ToLower(strings.TrimSpace(email))
	filter := bson.D{{Key: "email", Value: target}}

	var user models.User
	queryError := store.collection("users").FindOne(requestContext, filter).Decode(&user)
	if errors.Is(queryError, mongo.ErrNoDocuments) {
		return models.User{}, repositories.ErrNotFound
	}

	return user, queryError
}

/**
 * FindUserByID retrieves a user document from MongoDB by its int64 _id.
 */
func (store *Store) FindUserByID(userID int64) (models.User, error) {
	requestContext, cancel := store.queryContext()
	defer cancel()

	filter := bson.D{{Key: "_id", Value: userID}}
	var user models.User
	queryError := store.collection("users").FindOne(requestContext, filter).Decode(&user)
	if errors.Is(queryError, mongo.ErrNoDocuments) {
		return models.User{}, repositories.ErrNotFound
	}

	return user, queryError
}

/**
 * UpdateUserPassword updates the stored password hash and timestamp for a user document.
 */
func (store *Store) UpdateUserPassword(userID int64, passwordHash string) error {
	requestContext, cancel := store.queryContext()
	defer cancel()

	filter := bson.D{{Key: "_id", Value: userID}}
	update := bson.D{{Key: "$set", Value: bson.D{
		{Key: "password_hash", Value: passwordHash},
		{Key: "updated_at", Value: time.Now().UTC()},
	}}}

	result, updateError := store.collection("users").UpdateOne(requestContext, filter, update)
	if updateError != nil {
		return updateError
	}

	if result.MatchedCount == 0 {
		return repositories.ErrNotFound
	}

	return nil
}
