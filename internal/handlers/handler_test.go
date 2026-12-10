package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"hr-backend/internal/domain"
)

func TestCreateUser(t *testing.T) {
	gin.SetMode(gin.TestMode)

	uc := &UseCaseMock{
		CreateUserFunc: func(ctx context.Context, u domain.User) (int64, error) {
			return 42, nil
		},
	}
	h := New(uc)

	body, _ := json.Marshal(domain.User{Name: "a", Email: "a@b.c"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/users", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Router().ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", w.Code)
	}
	if len(uc.CreateUserCalls()) != 1 {
		t.Fatalf("expected 1 call, got %d", len(uc.CreateUserCalls()))
	}
}

func TestListUsers(t *testing.T) {
	gin.SetMode(gin.TestMode)

	uc := &UseCaseMock{
		ListUsersFunc: func(ctx context.Context) ([]domain.User, error) {
			return []domain.User{{ID: 1, Name: "a", Email: "a@b.c"}}, nil
		},
	}
	h := New(uc)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/users", nil)
	w := httptest.NewRecorder()

	h.Router().ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}
