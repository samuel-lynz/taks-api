package routes

import (
	"net/http"

	"github.com/samuel-lynz/go-task-api/internal/handlers"
	"github.com/samuel-lynz/go-task-api/internal/middleware"
)

// internal/routes/routes.go — final wiring
func Register(mux *http.ServeMux, h *handlers.TaskHandler, a *handlers.AuthHandler, secret []byte) {
	auth := middleware.Auth(secret)
	mux.HandleFunc("POST /api/register", a.Register)
	mux.HandleFunc("POST /api/login", a.Login)
	mux.Handle("GET /api/tasks", auth(http.HandlerFunc(h.List)))
	mux.Handle("GET /api/tasks/{id}", auth(http.HandlerFunc(h.Get)))
	mux.Handle("POST /api/tasks", auth(http.HandlerFunc(h.Create)))
	mux.Handle("PUT /api/tasks/{id}", auth(http.HandlerFunc(h.Update)))
	mux.Handle("DELETE /api/tasks/{id}", auth(http.HandlerFunc(h.Delete)))
}
