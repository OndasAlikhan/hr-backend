package usecase

import (
	"context"

	"hr-backend/internal/domain"
)

//go:generate moq -rm -out user_repository_mock.go . UserRepository
type UserRepository interface {
	Create(ctx context.Context, u domain.User) (int64, error)
	List(ctx context.Context) ([]domain.User, error)
	CountStale(ctx context.Context) (int, error)
}

//go:generate moq -rm -out article_repository_mock.go . ArticleRepository
type ArticleRepository interface {
	Create(ctx context.Context, a domain.Article) (int64, error)
	Get(ctx context.Context, id int64) (domain.Article, error)
	List(ctx context.Context) ([]domain.Article, error)
	Update(ctx context.Context, a domain.Article) error
	Delete(ctx context.Context, id int64) error
}
