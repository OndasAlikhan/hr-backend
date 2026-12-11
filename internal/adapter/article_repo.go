package adapter

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/jmoiron/sqlx"

	"hr-backend/internal/domain"
)

const articleColumns = `id, author_id, slug, title, content, cover_url, status, published_at, created_at, updated_at, archived_at`

const articleWithAuthorSelect = `
SELECT a.id, a.author_id, a.slug, a.title, a.content, a.cover_url, a.status,
       a.published_at, a.created_at, a.updated_at, a.archived_at,
       u.full_name AS author_full_name, u.avatar_url AS author_avatar_url,
       u.position AS author_position, u.bio AS author_bio
FROM articles a
JOIN users u ON u.id = a.author_id`

type articleWithAuthorRow struct {
	domain.Article
	AuthorFullName  *string `db:"author_full_name"`
	AuthorAvatarURL *string `db:"author_avatar_url"`
	AuthorPosition  *string `db:"author_position"`
	AuthorBio       *string `db:"author_bio"`
}

func (row articleWithAuthorRow) toDomain() domain.ArticleWithAuthor {
	return domain.ArticleWithAuthor{
		Article: row.Article,
		Author: domain.User{
			ID:        row.AuthorID,
			FullName:  row.AuthorFullName,
			AvatarURL: row.AuthorAvatarURL,
			Position:  row.AuthorPosition,
			Bio:       row.AuthorBio,
		},
	}
}

type ArticleRepo struct {
	db *sqlx.DB
}

func NewArticleRepo(db *sqlx.DB) *ArticleRepo {
	return &ArticleRepo{db: db}
}

func (r *ArticleRepo) Create(ctx context.Context, a domain.Article) (domain.Article, error) {
	var out domain.Article
	err := r.db.GetContext(ctx, &out,
		`INSERT INTO articles (author_id, slug, title, content, cover_url, status)
		 VALUES ($1, $2, $3, $4, $5, $6) RETURNING `+articleColumns,
		a.AuthorID, a.Slug, a.Title, a.Content, a.CoverURL, a.Status)
	return out, err
}

func (r *ArticleRepo) SlugExists(ctx context.Context, slug string) (bool, error) {
	var exists bool
	err := r.db.GetContext(ctx, &exists,
		`SELECT EXISTS(SELECT 1 FROM articles WHERE slug = $1)`, slug)
	return exists, err
}

func (r *ArticleRepo) GetByID(ctx context.Context, id string) (domain.Article, error) {
	var a domain.Article
	err := r.db.GetContext(ctx, &a,
		`SELECT `+articleColumns+` FROM articles WHERE id = $1`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Article{}, domain.ErrNotFound
	}
	return a, err
}

func (r *ArticleRepo) GetPublishedBySlug(ctx context.Context, slug string) (domain.ArticleWithAuthor, error) {
	var row articleWithAuthorRow
	err := r.db.GetContext(ctx, &row,
		articleWithAuthorSelect+` WHERE a.status = 'PUBLISHED' AND a.slug = $1`, slug)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ArticleWithAuthor{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.ArticleWithAuthor{}, err
	}
	return row.toDomain(), nil
}

func (r *ArticleRepo) Update(ctx context.Context, a domain.Article) (domain.Article, error) {
	var out domain.Article
	err := r.db.GetContext(ctx, &out,
		`UPDATE articles SET title = $1, content = $2, cover_url = $3, status = $4,
		 published_at = $5, archived_at = $6, updated_at = now()
		 WHERE id = $7 RETURNING `+articleColumns,
		a.Title, a.Content, a.CoverURL, a.Status, a.PublishedAt, a.ArchivedAt, a.ID)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Article{}, domain.ErrNotFound
	}
	return out, err
}

func (r *ArticleRepo) ListPublished(ctx context.Context, limit, offset int) ([]domain.ArticleWithAuthor, int, error) {
	var total int
	if err := r.db.GetContext(ctx, &total,
		`SELECT count(*) FROM articles WHERE status = 'PUBLISHED'`); err != nil {
		return nil, 0, err
	}

	var rows []articleWithAuthorRow
	err := r.db.SelectContext(ctx, &rows,
		articleWithAuthorSelect+` WHERE a.status = 'PUBLISHED'
		 ORDER BY a.published_at DESC, a.id DESC LIMIT $1 OFFSET $2`,
		limit, offset)
	if err != nil {
		return nil, 0, err
	}
	return mapRows(rows), total, nil
}

func (r *ArticleRepo) ListPublishedByAuthor(ctx context.Context, authorID string, limit, offset int) ([]domain.ArticleWithAuthor, int, error) {
	var total int
	if err := r.db.GetContext(ctx, &total,
		`SELECT count(*) FROM articles WHERE status = 'PUBLISHED' AND author_id = $1`,
		authorID); err != nil {
		return nil, 0, err
	}

	var rows []articleWithAuthorRow
	err := r.db.SelectContext(ctx, &rows,
		articleWithAuthorSelect+` WHERE a.status = 'PUBLISHED' AND a.author_id = $1
		 ORDER BY a.published_at DESC, a.id DESC LIMIT $2 OFFSET $3`,
		authorID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	return mapRows(rows), total, nil
}

func (r *ArticleRepo) ListAdmin(ctx context.Context, f domain.ArticleFilter) ([]domain.Article, int, error) {
	var conds []string
	var args []any
	if f.AuthorID != nil {
		args = append(args, *f.AuthorID)
		conds = append(conds, fmt.Sprintf("author_id = $%d", len(args)))
	}
	if f.Status != nil {
		args = append(args, *f.Status)
		conds = append(conds, fmt.Sprintf("status = $%d", len(args)))
	}
	where := ""
	if len(conds) > 0 {
		where = " WHERE " + strings.Join(conds, " AND ")
	}

	var total int
	if err := r.db.GetContext(ctx, &total,
		`SELECT count(*) FROM articles`+where, args...); err != nil {
		return nil, 0, err
	}

	args = append(args, f.Limit, f.Offset)
	query := `SELECT ` + articleColumns + ` FROM articles` + where +
		fmt.Sprintf(` ORDER BY updated_at DESC, id DESC LIMIT $%d OFFSET $%d`, len(args)-1, len(args))

	articles := []domain.Article{}
	if err := r.db.SelectContext(ctx, &articles, query, args...); err != nil {
		return nil, 0, err
	}
	return articles, total, nil
}

func mapRows(rows []articleWithAuthorRow) []domain.ArticleWithAuthor {
	out := make([]domain.ArticleWithAuthor, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.toDomain())
	}
	return out
}
