// internal/repository/user_repository.go
package repository

import (
	"context"
	"errors"

	"github.com/samuel-lynz/go-task-api/internal/models"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

var (
	ErrNotFound   = errors.New("not found")
	ErrEmailTaken = errors.New("email already registered")
)

type UserRepository interface {
	Create(ctx context.Context, u models.User) error
	GetByEmail(ctx context.Context, email string) (models.User, error)
}

type MongoUserRepository struct {
	Coll *mongo.Collection
}

func NewMongoUserRepository(client *mongo.Client, dbName string) *MongoUserRepository {
	return &MongoUserRepository{Coll: client.Database(dbName).Collection("users")}
}

func (r *MongoUserRepository) Create(ctx context.Context, u models.User) error {
	_, err := r.Coll.InsertOne(ctx, u)
	if mongo.IsDuplicateKeyError(err) { // unique index fires → 409 Conflict later
		return ErrEmailTaken
	}
	return err
}

func (r *MongoUserRepository) GetByEmail(ctx context.Context, email string) (models.User, error) {
	var u models.User
	err := r.Coll.FindOne(ctx, bson.M{"email": email}).Decode(&u) // typed filter = injection-safe
	if errors.Is(err, mongo.ErrNoDocuments) {
		return models.User{}, ErrNotFound
	}
	return u, err
}

// func (r *MongoUserRepository) ValidateAccount(ctx context.Context, email models.User ) (models.User, error) {
// 	var u models.User 
// 	err := r.Coll.FindOne(ctx, bson.M{"email": email}).Decode(&u)
	
// } 
