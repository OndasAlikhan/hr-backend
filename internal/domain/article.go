package domain

import "time"

type ArticleStatus string

const (
	StatusDraft       ArticleStatus = "DRAFT"
	StatusPublished   ArticleStatus = "PUBLISHED"
	StatusUnpublished ArticleStatus = "UNPUBLISHED"
	StatusArchived    ArticleStatus = "ARCHIVED"
)

func (s ArticleStatus) Valid() bool {
	switch s {
	case StatusDraft, StatusPublished, StatusUnpublished, StatusArchived:
		return true
	}
	return false
}

type Article struct {
	ID          string        `db:"id"`
	AuthorID    string        `db:"author_id"`
	Slug        string        `db:"slug"`
	Title       string        `db:"title"`
	Content     string        `db:"content"`
	CoverURL    *string       `db:"cover_url"`
	Status      ArticleStatus `db:"status"`
	PublishedAt *time.Time    `db:"published_at"`
	CreatedAt   time.Time     `db:"created_at"`
	UpdatedAt   time.Time     `db:"updated_at"`
	ArchivedAt  *time.Time    `db:"archived_at"`
}

type ArticleWithAuthor struct {
	Article
	Author User
}

type ArticleFilter struct {
	AuthorID *string
	Status   *ArticleStatus
	Limit    int
	Offset   int
}
