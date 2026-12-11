package handlers

import (
	"encoding/json"
	"time"

	"hr-backend/internal/domain"
)

// optString tracks whether a JSON field was present (set) and whether it was
// an explicit null (valid == false).
type optString struct {
	set   bool
	valid bool
	value string
}

func (o *optString) UnmarshalJSON(b []byte) error {
	o.set = true
	if string(b) == "null" {
		o.valid = false
		return nil
	}
	o.valid = true
	return json.Unmarshal(b, &o.value)
}

type createArticleReq struct {
	Title    optString `json:"title"`
	Content  optString `json:"content"`
	CoverURL optString `json:"cover_url"`
}

type updateArticleReq struct {
	Title    optString `json:"title"`
	Content  optString `json:"content"`
	CoverURL optString `json:"cover_url"`
}

type updateProfileReq struct {
	FullName  optString `json:"full_name"`
	AvatarURL optString `json:"avatar_url"`
	Position  optString `json:"position"`
	Bio       optString `json:"bio"`
}

type authorSummary struct {
	ID        string  `json:"id"`
	FullName  *string `json:"full_name"`
	AvatarURL *string `json:"avatar_url"`
	Position  *string `json:"position"`
}

type authorProfile struct {
	authorSummary
	Bio *string `json:"bio"`
}

type publicArticleSummary struct {
	ID          string        `json:"id"`
	Slug        string        `json:"slug"`
	Title       string        `json:"title"`
	CoverURL    *string       `json:"cover_url"`
	PublishedAt time.Time     `json:"published_at"`
	Author      authorSummary `json:"author"`
}

type publicArticle struct {
	publicArticleSummary
	Content string `json:"content"`
}

type adminArticleSummary struct {
	ID          string               `json:"id"`
	AuthorID    string               `json:"author_id"`
	Slug        string               `json:"slug"`
	Title       string               `json:"title"`
	CoverURL    *string              `json:"cover_url"`
	Status      domain.ArticleStatus `json:"status"`
	CreatedAt   time.Time            `json:"created_at"`
	UpdatedAt   time.Time            `json:"updated_at"`
	PublishedAt *time.Time           `json:"published_at"`
	ArchivedAt  *time.Time           `json:"archived_at"`
}

type adminArticle struct {
	adminArticleSummary
	Content string `json:"content"`
}

type page[T any] struct {
	Items    []T `json:"items"`
	Page     int `json:"page"`
	PageSize int `json:"page_size"`
	Total    int `json:"total"`
}

func newPage[T any](items []T, pp pageParams, total int) page[T] {
	if items == nil {
		items = []T{}
	}
	return page[T]{Items: items, Page: pp.page, PageSize: pp.pageSize, Total: total}
}

func toAuthorSummary(u domain.User) authorSummary {
	return authorSummary{ID: u.ID, FullName: u.FullName, AvatarURL: u.AvatarURL, Position: u.Position}
}

func toAuthorProfile(u domain.User) authorProfile {
	return authorProfile{authorSummary: toAuthorSummary(u), Bio: u.Bio}
}

func toPublicArticleSummary(a domain.ArticleWithAuthor) publicArticleSummary {
	var published time.Time
	if a.PublishedAt != nil {
		published = a.PublishedAt.UTC()
	}
	return publicArticleSummary{
		ID:          a.ID,
		Slug:        a.Slug,
		Title:       a.Title,
		CoverURL:    a.CoverURL,
		PublishedAt: published,
		Author:      toAuthorSummary(a.Author),
	}
}

func toPublicArticle(a domain.ArticleWithAuthor) publicArticle {
	return publicArticle{publicArticleSummary: toPublicArticleSummary(a), Content: a.Content}
}

func toAdminArticleSummary(a domain.Article) adminArticleSummary {
	return adminArticleSummary{
		ID:          a.ID,
		AuthorID:    a.AuthorID,
		Slug:        a.Slug,
		Title:       a.Title,
		CoverURL:    a.CoverURL,
		Status:      a.Status,
		CreatedAt:   a.CreatedAt.UTC(),
		UpdatedAt:   a.UpdatedAt.UTC(),
		PublishedAt: utcPtr(a.PublishedAt),
		ArchivedAt:  utcPtr(a.ArchivedAt),
	}
}

func toAdminArticle(a domain.Article) adminArticle {
	return adminArticle{adminArticleSummary: toAdminArticleSummary(a), Content: a.Content}
}

func utcPtr(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	u := t.UTC()
	return &u
}
