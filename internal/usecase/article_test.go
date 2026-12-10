package usecase

import (
	"context"
	"errors"
	"testing"

	"hr-backend/internal/domain"
)

func TestCreateArticle(t *testing.T) {
	repo := &ArticleRepositoryMock{
		CreateFunc: func(ctx context.Context, a domain.Article) (int64, error) {
			return 7, nil
		},
	}
	uc := New(&UserRepositoryMock{}, repo)

	id, err := uc.CreateArticle(context.Background(), domain.Article{Title: "t", Content: "c"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id != 7 {
		t.Fatalf("expected id 7, got %d", id)
	}
}

func TestGetArticleNotFound(t *testing.T) {
	repo := &ArticleRepositoryMock{
		GetFunc: func(ctx context.Context, id int64) (domain.Article, error) {
			return domain.Article{}, domain.ErrNotFound
		},
	}
	uc := New(&UserRepositoryMock{}, repo)

	_, err := uc.GetArticle(context.Background(), 1)
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
