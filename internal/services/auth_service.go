// internal/services/auth_service.go
package services

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/samuel-lynz/go-task-api/internal/models"
	"github.com/samuel-lynz/go-task-api/internal/repository"
	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	Users  repository.UserRepository
	Secret []byte
}

func (s *AuthService) Register(ctx context.Context, email, password string) (models.User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if !strings.Contains(email, "@") {
		return models.User{}, errors.New("valid email is required")
	}

	_, err := s.Users.GetByEmail(ctx, email)
	if err == nil {
		return models.User{}, errors.New("email already exist")
	}

	if len(password) < 8 {
		return models.User{}, errors.New("password must be at least 8 characters")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return models.User{}, err
	}
	u := models.User{ID: bson.NewObjectID(), Email: email, PasswordHash: string(hash), CreatedAt: time.Now()}
	if err := s.Users.Create(ctx, u); err != nil {
		return models.User{}, err
	}
	return u, nil
}

func (s *AuthService) Login(ctx context.Context, email, password string) (string, error) {
	u, err := s.Users.GetByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
	if err != nil {
		return "", errors.New("invalid credentials") // don't reveal which part failed
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		return "", errors.New("invalid credentials")
	}
	claims := jwt.MapClaims{
		"sub": u.ID.Hex(),
		"iat": time.Now().Unix(),
		"exp": time.Now().Add(24 * time.Hour).Unix(),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.Secret)
}
