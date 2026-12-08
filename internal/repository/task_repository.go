package repository

import (
	"context"
	"errors"
	"time"

	"github.com/samuel-lynz/go-task-api/internal/models"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type TaskRepository interface {
	Create(ctx context.Context, task models.Task) (models.Task, error)
	GetByID(ctx context.Context, id bson.ObjectID) (models.Task, error)
	GetAll(ctx context.Context) ([]models.Task, error)
	Update(ctx context.Context, id bson.ObjectID, task models.Task) (models.Task, error)
	Delete(ctx context.Context, id bson.ObjectID) error
}

type MongoTaskStore struct {
	coll *mongo.Collection
}

func NewMongoTaskStore(client *mongo.Client, dbName string) *MongoTaskStore {
	return &MongoTaskStore{coll: client.Database(dbName).Collection("tasks")}
}

var errNotFound = errors.New("task not found")

func (s *MongoTaskStore) Create(ctx context.Context, task models.Task) (models.Task, error) {
	now := time.Now()
	task.ID = bson.NewObjectID() // the BIGSERIAL replacement
	task.CreatedAt = now
	task.UpdatedAt = now
	_, err := s.coll.InsertOne(ctx, task)
	return task, err
}

func (s *MongoTaskStore) GetByID(ctx context.Context, id bson.ObjectID) (models.Task, error) {
	var task models.Task
	err := s.coll.FindOne(ctx, bson.M{"_id": id}).Decode(&task) // SELECT ... WHERE id = ?
	if errors.Is(err, mongo.ErrNoDocuments) {
		return models.Task{}, errNotFound
	}
	return task, err
}

func (s *MongoTaskStore) GetAll(ctx context.Context) ([]models.Task, error) {
	tasks := []models.Task{}
	cursor, err := s.coll.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	if err := cursor.All(ctx, &tasks); err != nil {
		return nil, err
	}
	return tasks, nil
}

func (s *MongoTaskStore) Update(ctx context.Context, id bson.ObjectID, task models.Task) (models.Task, error) {
	update := bson.M{"$set": bson.M{
		"title":       task.Title,
		"description": task.Description,
		"completed":   task.Completed,
		"updatedAt":   time.Now(),
	}}
	res, err := s.coll.UpdateOne(ctx, bson.M{"_id": id}, update)
	if err != nil {
		return models.Task{}, err
	}
	if res.MatchedCount == 0 {
		return models.Task{}, errNotFound
	}
	return s.GetByID(ctx, id)
}

func (s *MongoTaskStore) Delete(ctx context.Context, id bson.ObjectID) error {
	res, err := s.coll.DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return errNotFound
	}
	return nil
}
