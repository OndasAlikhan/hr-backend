package usecase

import (
	"context"

	"hr-backend/internal/domain"
)

//go:generate moq -rm -out user_repository_mock.go . UserRepository
type UserRepository interface {
	Create(ctx context.Context, u domain.User) (domain.User, error)
	GetByKeycloakID(ctx context.Context, keycloakID string) (domain.User, error)
	GetByID(ctx context.Context, id string) (domain.User, error)
	Update(ctx context.Context, u domain.User) (domain.User, error)
	List(ctx context.Context, limit, offset int) ([]domain.User, error)
	Count(ctx context.Context) (int, error)
}

//go:generate moq -rm -out article_repository_mock.go . ArticleRepository
type ArticleRepository interface {
	Create(ctx context.Context, a domain.Article) (domain.Article, error)
	SlugExists(ctx context.Context, slug string) (bool, error)
	GetByID(ctx context.Context, id string) (domain.Article, error)
	GetPublishedBySlug(ctx context.Context, slug string) (domain.ArticleWithAuthor, error)
	Update(ctx context.Context, a domain.Article) (domain.Article, error)
	ListPublished(ctx context.Context, limit, offset int) ([]domain.ArticleWithAuthor, int, error)
	ListPublishedByAuthor(ctx context.Context, authorID string, limit, offset int) ([]domain.ArticleWithAuthor, int, error)
	ListAdmin(ctx context.Context, f domain.ArticleFilter) ([]domain.Article, int, error)
}

//go:generate moq -rm -out vacancy_repository_mock.go . VacancyRepository
type VacancyRepository interface {
	SaveSync(ctx context.Context, vacancies []domain.Vacancy) (domain.SyncResult, error)
	List(ctx context.Context, limit, offset int) ([]domain.Vacancy, int, error)
}

//go:generate moq -rm -out sobes_client_mock.go . SobesClient
type SobesClient interface {
	FetchVacancies(ctx context.Context) ([]domain.Vacancy, error)
}
