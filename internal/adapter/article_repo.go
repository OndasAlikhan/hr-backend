package adapter

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jmoiron/sqlx"

	"hr-backend/internal/domain"
)

type ArticleRepo struct {
	db *sqlx.DB
}

func NewArticleRepo(db *sqlx.DB) *ArticleRepo {
	return &ArticleRepo{db: db}
}

func (r *ArticleRepo) Create(ctx context.Context, a domain.Article) (int64, error) {
	var id int64
	err := r.db.QueryRowxContext(ctx,
		`INSERT INTO articles (title, content) VALUES ($1, $2) RETURNING id`,
		a.Title, a.Content,
	).Scan(&id)
	return id, err
}

func (r *ArticleRepo) Get(ctx context.Context, id int64) (domain.Article, error) {
	var a domain.Article
	err := r.db.GetContext(ctx, &a,
		`SELECT id, title, content, created_at, updated_at FROM articles WHERE id = $1`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Article{}, domain.ErrNotFound
	}
	return a, err
}

func (r *ArticleRepo) List(ctx context.Context) ([]domain.Article, error) {
	var articles []domain.Article
	err := r.db.SelectContext(ctx, &articles,
		`SELECT id, title, content, created_at, updated_at FROM articles ORDER BY id`)
	return articles, err
}

func (r *ArticleRepo) Update(ctx context.Context, a domain.Article) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE articles SET title = $1, content = $2, updated_at = now() WHERE id = $3`,
		a.Title, a.Content, a.ID)
	if err != nil {
		return err
	}
	return affected(res)
}

func (r *ArticleRepo) Delete(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM articles WHERE id = $1`, id)
	if err != nil {
		return err
	}
	return affected(res)
}

func affected(res sql.Result) error {
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}
