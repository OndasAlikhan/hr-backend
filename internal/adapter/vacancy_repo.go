package adapter

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"

	"hr-backend/internal/domain"
)

const vacancyColumns = `id, sobes_id, vacancy_id_number, name, source_status, city, salary_min, salary_max,
	currency_code, schedule, employment, experience, type, published_at, content_hash, local_status,
	synced_at, created_at, updated_at, archived_at`

type VacancyRepo struct {
	db *sqlx.DB
}

func NewVacancyRepo(db *sqlx.DB) *VacancyRepo {
	return &VacancyRepo{db: db}
}

// SaveSync upserts the fetched vacancies and archives the active ones that were
// not returned by the source. Everything runs in a single transaction so a
// failure leaves the stored data untouched.
func (r *VacancyRepo) SaveSync(ctx context.Context, vacancies []domain.Vacancy) (domain.SyncResult, error) {
	res := domain.SyncResult{Fetched: len(vacancies)}
	if len(vacancies) == 0 {
		return res, nil
	}

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return res, err
	}
	defer func() { _ = tx.Rollback() }()

	seen := make([]string, 0, len(vacancies))
	for _, v := range vacancies {
		var existing struct {
			ContentHash string `db:"content_hash"`
			LocalStatus string `db:"local_status"`
		}
		err := tx.GetContext(ctx, &existing,
			`SELECT content_hash, local_status FROM vacancies WHERE sobes_id = $1 FOR UPDATE`, v.SobesID)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			if err := insertVacancy(ctx, tx, v); err != nil {
				return res, err
			}
			res.Created++
		case err != nil:
			return res, err
		default:
			if existing.ContentHash != v.ContentHash || existing.LocalStatus == string(domain.VacancyArchived) {
				if err := updateVacancy(ctx, tx, v); err != nil {
					return res, err
				}
				res.Updated++
			} else {
				if _, err := tx.ExecContext(ctx,
					`UPDATE vacancies SET synced_at = now() WHERE sobes_id = $1`, v.SobesID); err != nil {
					return res, err
				}
				res.Unchanged++
			}
		}
		seen = append(seen, v.SobesID)
	}

	result, err := tx.ExecContext(ctx,
		`UPDATE vacancies SET local_status = 'ARCHIVED', archived_at = now(), updated_at = now()
		 WHERE local_status = 'ACTIVE' AND NOT (sobes_id = ANY($1))`, pq.Array(seen))
	if err != nil {
		return res, err
	}
	archived, err := result.RowsAffected()
	if err != nil {
		return res, err
	}
	res.Archived = int(archived)

	if err := tx.Commit(); err != nil {
		return res, err
	}
	return res, nil
}

func insertVacancy(ctx context.Context, tx *sqlx.Tx, v domain.Vacancy) error {
	_, err := tx.ExecContext(ctx,
		`INSERT INTO vacancies (sobes_id, vacancy_id_number, name, source_status, city, salary_min, salary_max,
			currency_code, schedule, employment, experience, type, published_at, raw, content_hash, local_status, synced_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, 'ACTIVE', now())`,
		v.SobesID, v.VacancyIDNumber, v.Name, v.SourceStatus, v.City, v.SalaryMin, v.SalaryMax,
		v.CurrencyCode, v.Schedule, v.Employment, v.Experience, v.Type, v.PublishedAt, string(v.Raw), v.ContentHash)
	return err
}

func updateVacancy(ctx context.Context, tx *sqlx.Tx, v domain.Vacancy) error {
	_, err := tx.ExecContext(ctx,
		`UPDATE vacancies SET vacancy_id_number = $2, name = $3, source_status = $4, city = $5,
			salary_min = $6, salary_max = $7, currency_code = $8, schedule = $9, employment = $10,
			experience = $11, type = $12, published_at = $13, raw = $14, content_hash = $15,
			local_status = 'ACTIVE', synced_at = now(), updated_at = now(), archived_at = NULL
		 WHERE sobes_id = $1`,
		v.SobesID, v.VacancyIDNumber, v.Name, v.SourceStatus, v.City, v.SalaryMin, v.SalaryMax,
		v.CurrencyCode, v.Schedule, v.Employment, v.Experience, v.Type, v.PublishedAt, string(v.Raw), v.ContentHash)
	return err
}

func (r *VacancyRepo) List(ctx context.Context, limit, offset int) ([]domain.Vacancy, int, error) {
	var total int
	if err := r.db.GetContext(ctx, &total, `SELECT count(*) FROM vacancies`); err != nil {
		return nil, 0, err
	}

	vacancies := []domain.Vacancy{}
	err := r.db.SelectContext(ctx, &vacancies,
		`SELECT `+vacancyColumns+` FROM vacancies ORDER BY synced_at DESC, id DESC LIMIT $1 OFFSET $2`,
		limit, offset)
	if err != nil {
		return nil, 0, err
	}
	return vacancies, total, nil
}
