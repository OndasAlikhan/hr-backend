package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"hr-backend/internal/domain"
)

type vacancyResponse struct {
	ID              string                    `json:"id"`
	SobesID         string                    `json:"sobes_id"`
	VacancyIDNumber *int64                    `json:"vacancy_id_number"`
	Name            string                    `json:"name"`
	SourceStatus    *string                   `json:"source_status"`
	City            *string                   `json:"city"`
	SalaryMin       *int64                    `json:"salary_min"`
	SalaryMax       *int64                    `json:"salary_max"`
	CurrencyCode    *string                   `json:"currency_code"`
	Schedule        *string                   `json:"schedule"`
	Employment      *string                   `json:"employment"`
	Experience      *string                   `json:"experience"`
	Type            *string                   `json:"type"`
	PublishedAt     *time.Time                `json:"published_at"`
	LocalStatus     domain.VacancyLocalStatus `json:"local_status"`
	SyncedAt        time.Time                 `json:"synced_at"`
	CreatedAt       time.Time                 `json:"created_at"`
	UpdatedAt       time.Time                 `json:"updated_at"`
	ArchivedAt      *time.Time                `json:"archived_at"`
}

func toVacancyResponse(v domain.Vacancy) vacancyResponse {
	return vacancyResponse{
		ID:              v.ID,
		SobesID:         v.SobesID,
		VacancyIDNumber: v.VacancyIDNumber,
		Name:            v.Name,
		SourceStatus:    v.SourceStatus,
		City:            v.City,
		SalaryMin:       v.SalaryMin,
		SalaryMax:       v.SalaryMax,
		CurrencyCode:    v.CurrencyCode,
		Schedule:        v.Schedule,
		Employment:      v.Employment,
		Experience:      v.Experience,
		Type:            v.Type,
		PublishedAt:     utcPtr(v.PublishedAt),
		LocalStatus:     v.LocalStatus,
		SyncedAt:        v.SyncedAt.UTC(),
		CreatedAt:       v.CreatedAt.UTC(),
		UpdatedAt:       v.UpdatedAt.UTC(),
		ArchivedAt:      utcPtr(v.ArchivedAt),
	}
}

func (h *Handler) syncVacancies(c *gin.Context) {
	res, err := h.uc.SyncVacancies(c.Request.Context())
	if err != nil {
		respond(c, mapDomainError(err))
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *Handler) listVacancies(c *gin.Context) {
	pp, apiErr := parsePage(c)
	if apiErr != nil {
		respond(c, apiErr)
		return
	}
	vacancies, total, err := h.uc.ListVacancies(c.Request.Context(), pp.limit(), pp.offset())
	if err != nil {
		respond(c, mapDomainError(err))
		return
	}
	items := make([]vacancyResponse, 0, len(vacancies))
	for _, v := range vacancies {
		items = append(items, toVacancyResponse(v))
	}
	c.JSON(http.StatusOK, newPage(items, pp, total))
}
