package usecase

import (
	"context"

	"hr-backend/internal/domain"
)

type UseCase struct {
	userRepo    UserRepository
	articleRepo ArticleRepository
}

func New(userRepo UserRepository, articleRepo ArticleRepository) *UseCase {
	return &UseCase{userRepo: userRepo, articleRepo: articleRepo}
}

func (uc *UseCase) CreateUser(ctx context.Context, u domain.User) (int64, error) {
	return uc.userRepo.Create(ctx, u)
}

func (uc *UseCase) ListUsers(ctx context.Context) ([]domain.User, error) {
	return uc.userRepo.List(ctx)
}

func (uc *UseCase) CountStaleUsers(ctx context.Context) (int, error) {
	return uc.userRepo.CountStale(ctx)
}

func (uc *UseCase) CreateArticle(ctx context.Context, a domain.Article) (int64, error) {
	return uc.articleRepo.Create(ctx, a)
}

func (uc *UseCase) GetArticle(ctx context.Context, id int64) (domain.Article, error) {
	return uc.articleRepo.Get(ctx, id)
}

func (uc *UseCase) ListArticles(ctx context.Context) ([]domain.Article, error) {
	return uc.articleRepo.List(ctx)
}

func (uc *UseCase) UpdateArticle(ctx context.Context, a domain.Article) error {
	return uc.articleRepo.Update(ctx, a)
}

func (uc *UseCase) DeleteArticle(ctx context.Context, id int64) error {
	return uc.articleRepo.Delete(ctx, id)
}
