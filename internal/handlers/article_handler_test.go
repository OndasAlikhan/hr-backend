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

func TestCreateArticle(t *testing.T) {
	gin.SetMode(gin.TestMode)

	uc := &UseCaseMock{
		CreateArticleFunc: func(ctx context.Context, a domain.Article) (int64, error) {
			return 7, nil
		},
	}
	h := New(uc)

	body, _ := json.Marshal(domain.Article{Title: "t", Content: "c"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/articles", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Router().ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", w.Code)
	}
}

func TestGetArticleNotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)

	uc := &UseCaseMock{
		GetArticleFunc: func(ctx context.Context, id int64) (domain.Article, error) {
			return domain.Article{}, domain.ErrNotFound
		},
	}
	h := New(uc)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/articles/99", nil)
	w := httptest.NewRecorder()

	h.Router().ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

func TestDeleteArticle(t *testing.T) {
	gin.SetMode(gin.TestMode)

	uc := &UseCaseMock{
		DeleteArticleFunc: func(ctx context.Context, id int64) error {
			return nil
		},
	}
	h := New(uc)

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/articles/1", nil)
	w := httptest.NewRecorder()

	h.Router().ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", w.Code)
	}
}
