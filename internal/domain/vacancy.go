package domain

import "time"

type VacancyLocalStatus string

const (
	VacancyActive   VacancyLocalStatus = "ACTIVE"
	VacancyArchived VacancyLocalStatus = "ARCHIVED"
)

type Vacancy struct {
	ID              string             `db:"id"`
	SobesID         string             `db:"sobes_id"`
	VacancyIDNumber *int64             `db:"vacancy_id_number"`
	Name            string             `db:"name"`
	SourceStatus    *string            `db:"source_status"`
	City            *string            `db:"city"`
	SalaryMin       *int64             `db:"salary_min"`
	SalaryMax       *int64             `db:"salary_max"`
	CurrencyCode    *string            `db:"currency_code"`
	Schedule        *string            `db:"schedule"`
	Employment      *string            `db:"employment"`
	Experience      *string            `db:"experience"`
	Type            *string            `db:"type"`
	PublishedAt     *time.Time         `db:"published_at"`
	Raw             []byte             `db:"-"`
	ContentHash     string             `db:"content_hash"`
	LocalStatus     VacancyLocalStatus `db:"local_status"`
	SyncedAt        time.Time          `db:"synced_at"`
	CreatedAt       time.Time          `db:"created_at"`
	UpdatedAt       time.Time          `db:"updated_at"`
	ArchivedAt      *time.Time         `db:"archived_at"`
}

// SyncResult summarizes a vacancies synchronization run.
type SyncResult struct {
	Fetched   int `json:"fetched"`
	Created   int `json:"created"`
	Updated   int `json:"updated"`
	Unchanged int `json:"unchanged"`
	Archived  int `json:"archived"`
}
