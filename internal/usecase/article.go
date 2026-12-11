package usecase

import (
	"context"
	"time"

	"hr-backend/internal/domain"
)

func (uc *UseCase) ListPublishedArticles(ctx context.Context, limit, offset int) ([]domain.ArticleWithAuthor, int, error) {
	return uc.articleRepo.ListPublished(ctx, limit, offset)
}

func (uc *UseCase) GetPublishedArticleBySlug(ctx context.Context, slug string) (domain.ArticleWithAuthor, error) {
	return uc.articleRepo.GetPublishedBySlug(ctx, slug)
}

func (uc *UseCase) ListAuthorPublishedArticles(ctx context.Context, authorID string, limit, offset int) ([]domain.ArticleWithAuthor, int, error) {
	if _, err := uc.userRepo.GetByID(ctx, authorID); err != nil {
		return nil, 0, err
	}
	return uc.articleRepo.ListPublishedByAuthor(ctx, authorID, limit, offset)
}

func (uc *UseCase) ListAdminArticles(ctx context.Context, p domain.Principal, status *domain.ArticleStatus, authorID *string, limit, offset int) ([]domain.Article, int, error) {
	f := domain.ArticleFilter{Status: status, Limit: limit, Offset: offset}

	if p.IsSuperAdmin() {
		f.AuthorID = authorID
		return uc.articleRepo.ListAdmin(ctx, f)
	}

	prof, found, err := uc.getProfile(ctx, p)
	if err != nil {
		return nil, 0, err
	}
	if !found {
		return []domain.Article{}, 0, nil
	}
	if authorID != nil && *authorID != prof.ID {
		return []domain.Article{}, 0, nil
	}
	id := prof.ID
	f.AuthorID = &id
	return uc.articleRepo.ListAdmin(ctx, f)
}

func (uc *UseCase) CreateArticle(ctx context.Context, p domain.Principal, in CreateArticleInput) (domain.Article, error) {
	prof, err := uc.ensureProfile(ctx, p)
	if err != nil {
		return domain.Article{}, err
	}
	slug, err := uc.uniqueSlug(ctx, in.Title)
	if err != nil {
		return domain.Article{}, err
	}
	return uc.articleRepo.Create(ctx, domain.Article{
		AuthorID: prof.ID,
		Slug:     slug,
		Title:    in.Title,
		Content:  in.Content,
		CoverURL: in.CoverURL,
		Status:   domain.StatusDraft,
	})
}

func (uc *UseCase) GetAdminArticle(ctx context.Context, p domain.Principal, id string) (domain.Article, error) {
	return uc.accessArticle(ctx, p, id)
}

func (uc *UseCase) UpdateArticle(ctx context.Context, p domain.Principal, id string, patch ArticlePatch) (domain.Article, error) {
	a, err := uc.accessArticle(ctx, p, id)
	if err != nil {
		return domain.Article{}, err
	}

	changed := false
	if patch.Title.Set && patch.Title.Value != nil && *patch.Title.Value != a.Title {
		a.Title = *patch.Title.Value
		changed = true
	}
	if patch.Content.Set && patch.Content.Value != nil && *patch.Content.Value != a.Content {
		a.Content = *patch.Content.Value
		changed = true
	}
	if patch.CoverURL.Set && !equalStrPtr(a.CoverURL, patch.CoverURL.Value) {
		a.CoverURL = patch.CoverURL.Value
		changed = true
	}

	if !changed {
		return a, nil
	}
	return uc.articleRepo.Update(ctx, a)
}

func (uc *UseCase) PublishArticle(ctx context.Context, p domain.Principal, id string) (domain.Article, error) {
	a, err := uc.accessArticle(ctx, p, id)
	if err != nil {
		return domain.Article{}, err
	}
	switch a.Status {
	case domain.StatusPublished:
		return a, nil
	case domain.StatusDraft, domain.StatusUnpublished:
		now := time.Now().UTC()
		a.Status = domain.StatusPublished
		a.PublishedAt = &now
		return uc.articleRepo.Update(ctx, a)
	default:
		return domain.Article{}, domain.ErrInvalidStatusTransition
	}
}

func (uc *UseCase) UnpublishArticle(ctx context.Context, p domain.Principal, id string) (domain.Article, error) {
	a, err := uc.accessArticle(ctx, p, id)
	if err != nil {
		return domain.Article{}, err
	}
	switch a.Status {
	case domain.StatusUnpublished:
		return a, nil
	case domain.StatusPublished:
		a.Status = domain.StatusUnpublished
		return uc.articleRepo.Update(ctx, a)
	default:
		return domain.Article{}, domain.ErrInvalidStatusTransition
	}
}

func (uc *UseCase) ArchiveArticle(ctx context.Context, p domain.Principal, id string) (domain.Article, error) {
	a, err := uc.accessArticle(ctx, p, id)
	if err != nil {
		return domain.Article{}, err
	}
	if a.Status == domain.StatusArchived {
		return a, nil
	}
	now := time.Now().UTC()
	a.Status = domain.StatusArchived
	a.ArchivedAt = &now
	return uc.articleRepo.Update(ctx, a)
}

// accessArticle loads an article enforcing role-based ownership. For author the
// article must belong to their profile, otherwise it is treated as not found.
func (uc *UseCase) accessArticle(ctx context.Context, p domain.Principal, id string) (domain.Article, error) {
	a, err := uc.articleRepo.GetByID(ctx, id)
	if err != nil {
		return domain.Article{}, err
	}
	if p.IsSuperAdmin() {
		return a, nil
	}
	prof, found, err := uc.getProfile(ctx, p)
	if err != nil {
		return domain.Article{}, err
	}
	if !found || a.AuthorID != prof.ID {
		return domain.Article{}, domain.ErrNotFound
	}
	return a, nil
}
