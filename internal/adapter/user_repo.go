package adapter

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jmoiron/sqlx"

	"hr-backend/internal/domain"
)

const userColumns = `id, keycloak_user_id, full_name, position, avatar_url, bio, created_at, updated_at`

type UserRepo struct {
	db *sqlx.DB
}

func NewUserRepo(db *sqlx.DB) *UserRepo {
	return &UserRepo{db: db}
}

func (r *UserRepo) Create(ctx context.Context, u domain.User) (domain.User, error) {
	var out domain.User
	err := r.db.GetContext(ctx, &out,
		`INSERT INTO users (keycloak_user_id) VALUES ($1) RETURNING `+userColumns,
		u.KeycloakUserID)
	return out, err
}

func (r *UserRepo) GetByKeycloakID(ctx context.Context, keycloakID string) (domain.User, error) {
	var u domain.User
	err := r.db.GetContext(ctx, &u,
		`SELECT `+userColumns+` FROM users WHERE keycloak_user_id = $1`, keycloakID)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.User{}, domain.ErrNotFound
	}
	return u, err
}

func (r *UserRepo) GetByID(ctx context.Context, id string) (domain.User, error) {
	var u domain.User
	err := r.db.GetContext(ctx, &u,
		`SELECT `+userColumns+` FROM users WHERE id = $1`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.User{}, domain.ErrNotFound
	}
	return u, err
}

func (r *UserRepo) Update(ctx context.Context, u domain.User) (domain.User, error) {
	var out domain.User
	err := r.db.GetContext(ctx, &out,
		`UPDATE users SET full_name = $1, position = $2, avatar_url = $3, bio = $4, updated_at = now()
		 WHERE id = $5 RETURNING `+userColumns,
		u.FullName, u.Position, u.AvatarURL, u.Bio, u.ID)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.User{}, domain.ErrNotFound
	}
	return out, err
}

func (r *UserRepo) List(ctx context.Context, limit, offset int) ([]domain.User, error) {
	users := []domain.User{}
	err := r.db.SelectContext(ctx, &users,
		`SELECT `+userColumns+` FROM users ORDER BY created_at DESC, id DESC LIMIT $1 OFFSET $2`,
		limit, offset)
	return users, err
}

func (r *UserRepo) Count(ctx context.Context) (int, error) {
	var n int
	err := r.db.GetContext(ctx, &n, `SELECT count(*) FROM users`)
	return n, err
}
