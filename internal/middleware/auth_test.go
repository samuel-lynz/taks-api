package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// internal/middleware/auth_test.go — missing token returns 401
func TestAuthMissingToken(t *testing.T) {
	handler := Auth([]byte("secret"))(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	req := httptest.NewRequest("GET", "/api/tasks", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d", rec.Code)
	}
}
