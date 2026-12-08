package services

import (
	"context"
	"errors"
	"strings"

	"github.com/samuel-lynz/go-task-api/internal/models"
	"github.com/samuel-lynz/go-task-api/internal/repository"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type TaskService struct {
	repo repository.TaskRepository
}

func NewTaskService(repo repository.TaskRepository) *TaskService {
	return &TaskService{repo: repo}
}

func (s *TaskService) Create(ctx context.Context, task models.Task) (models.Task, error) {
	if strings.TrimSpace(task.Title) == "" {
		return models.Task{}, errors.New("title is required")
	}
	return s.repo.Create(ctx, task)
}

func (s *TaskService) GetByID(ctx context.Context, id bson.ObjectID) (models.Task, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *TaskService) GetAll(ctx context.Context) ([]models.Task, error) {
	return s.repo.GetAll(ctx)
}

func (s *TaskService) Update(ctx context.Context, id bson.ObjectID, task models.Task) (models.Task, error) {
	return s.repo.Update(ctx, id, task)
}

func (s *TaskService) Delete(ctx context.Context, id bson.ObjectID) error {
	return s.repo.Delete(ctx, id)
}
