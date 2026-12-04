package mongodb

import (
	"errors"
	"strings"
	"time"

	"github.com/nuhptr/karyaflow/backend/internal/models"
	"github.com/nuhptr/karyaflow/backend/internal/repositories"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

/**
 * CreateUser inserts a new user document in MongoDB after generating a
 * sequence ID and normalizing the email address.
 */
func (store *Store) CreateUser(user models.User) (models.User, error) {
	ctx, cancel := store.queryContext()
	defer cancel()

	nextSeq, err := store.nextID(ctx, "users")
	if err != nil {
		return models.User{}, err
	}

	now := time.Now().UTC()
	user.ID = nextSeq
	user.Email = strings.ToLower(strings.TrimSpace(user.Email))
	user.CreatedAt = now
	user.UpdatedAt = now

	if _, err := store.collection("users").InsertOne(ctx, user); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return models.User{}, repositories.ErrConflict
		}
		return models.User{}, err
	}
	return user, nil
}

/**
 * FindUserByEmail queries the users collection by normalized email address
 * using a parameterized BSON filter.
 */
func (store *Store) FindUserByEmail(email string) (models.User, error) {
	ctx, cancel := store.queryContext()
	defer cancel()

	target := strings.ToLower(strings.TrimSpace(email))
	filter := bson.D{{Key: "email", Value: target}}

	var user models.User
	err := store.collection("users").FindOne(ctx, filter).Decode(&user)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return models.User{}, repositories.ErrNotFound
	}
	return user, err
}

/**
 * FindUserByID retrieves a user document from MongoDB by its int64 _id.
 */
func (store *Store) FindUserByID(userID int64) (models.User, error) {
	ctx, cancel := store.queryContext()
	defer cancel()

	filter := bson.D{{Key: "_id", Value: userID}}
	var user models.User
	err := store.collection("users").FindOne(ctx, filter).Decode(&user)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return models.User{}, repositories.ErrNotFound
	}
	return user, err
}
