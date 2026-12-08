package main

import (
	"context"
	"log"
	"net/http"

	"github.com/samuel-lynz/go-task-api/internal/config"
	"github.com/samuel-lynz/go-task-api/internal/database"
	"github.com/samuel-lynz/go-task-api/internal/handlers"
	"github.com/samuel-lynz/go-task-api/internal/middleware"
	"github.com/samuel-lynz/go-task-api/internal/repository"
	"github.com/samuel-lynz/go-task-api/internal/routes"
	"github.com/samuel-lynz/go-task-api/internal/services"
)

func main() {
	cfg := config.Load()
	ctx := context.Background()

	client, err := database.Connect(ctx, cfg.MongoURI)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Disconnect(ctx) }()

	repo := repository.NewMongoTaskStore(client, cfg.MongoDB)
	svc := services.NewTaskService(repo)
	h := handlers.NewTaskHandler(svc)

	userRepo := repository.NewMongoUserRepository(client, cfg.MongoDB)
	authSvc := &services.AuthService{
		Users:  userRepo,
		Secret: []byte(cfg.JWTSecret),
	}
	authHandler := handlers.NewAuthHandler(authSvc)

	mux := http.NewServeMux()
	routes.Register(mux, h, authHandler, authSvc.Secret)

	log.Println("listening on :" + cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, middleware.Logger(mux)))
}
