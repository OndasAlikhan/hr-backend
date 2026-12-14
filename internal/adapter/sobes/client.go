package sobes

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"hr-backend/internal/domain"
)

const pageLimit = 200

type Client struct {
	baseURL string
	token   string
	http    *http.Client
}

func NewClient(baseURL, token string) *Client {
	return &Client{
		baseURL: baseURL,
		token:   token,
		http:    &http.Client{Timeout: 30 * time.Second},
	}
}

type listResponse struct {
	Docs       []json.RawMessage `json:"docs"`
	Page       int               `json:"page"`
	TotalPages int               `json:"totalPages"`
	TotalDocs  int               `json:"totalDocs"`
}

type vacancyDTO struct {
	ID              string     `json:"id"`
	VacancyIDNumber *int64     `json:"vacancyIdNumber"`
	Name            string     `json:"name"`
	Status          *string    `json:"status"`
	City            *string    `json:"city"`
	SalaryMin       *int64     `json:"salaryMin"`
	SalaryMax       *int64     `json:"salaryMax"`
	Schedule        *string    `json:"schedule"`
	Employment      *string    `json:"employment"`
	Experience      *string    `json:"experience"`
	Type            *string    `json:"type"`
	PublishedAt     *time.Time `json:"publishedAt"`
	Currency        *struct {
		Code string `json:"code"`
	} `json:"currency"`
	CurrencyCode *string `json:"currencyCode"`
}

// FetchVacancies retrieves all vacancies from Sobes, following pagination. Any
// non-2xx response or transport error returns domain.ErrUpstreamUnavailable so
// the caller leaves the stored data untouched.
func (c *Client) FetchVacancies(ctx context.Context) ([]domain.Vacancy, error) {
	var out []domain.Vacancy
	page := 1
	for {
		resp, err := c.fetchPage(ctx, page)
		if err != nil {
			return nil, err
		}
		for _, raw := range resp.Docs {
			v, err := mapVacancy(raw)
			if err != nil {
				return nil, fmt.Errorf("map vacancy: %w", err)
			}
			out = append(out, v)
		}
		if resp.TotalPages <= page || len(resp.Docs) == 0 {
			break
		}
		page++
	}
	return out, nil
}

func (c *Client) fetchPage(ctx context.Context, page int) (listResponse, error) {
	u, err := url.Parse(c.baseURL + "/hr/vacancies")
	if err != nil {
		return listResponse{}, err
	}
	q := u.Query()
	q.Set("page", strconv.Itoa(page))
	q.Set("limit", strconv.Itoa(pageLimit))
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return listResponse{}, err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)

	resp, err := c.http.Do(req)
	if err != nil {
		return listResponse{}, fmt.Errorf("%w: %v", domain.ErrUpstreamUnavailable, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return listResponse{}, fmt.Errorf("%w: status %d", domain.ErrUpstreamUnavailable, resp.StatusCode)
	}

	var body listResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return listResponse{}, fmt.Errorf("%w: decode: %v", domain.ErrUpstreamUnavailable, err)
	}
	return body, nil
}

func mapVacancy(raw json.RawMessage) (domain.Vacancy, error) {
	var dto vacancyDTO
	if err := json.Unmarshal(raw, &dto); err != nil {
		return domain.Vacancy{}, err
	}

	canonical, err := canonicalJSON(raw)
	if err != nil {
		return domain.Vacancy{}, err
	}
	sum := sha256.Sum256(canonical)

	currency := dto.CurrencyCode
	if dto.Currency != nil && dto.Currency.Code != "" {
		code := dto.Currency.Code
		currency = &code
	}

	return domain.Vacancy{
		SobesID:         dto.ID,
		VacancyIDNumber: dto.VacancyIDNumber,
		Name:            dto.Name,
		SourceStatus:    dto.Status,
		City:            dto.City,
		SalaryMin:       dto.SalaryMin,
		SalaryMax:       dto.SalaryMax,
		CurrencyCode:    currency,
		Schedule:        dto.Schedule,
		Employment:      dto.Employment,
		Experience:      dto.Experience,
		Type:            dto.Type,
		PublishedAt:     dto.PublishedAt,
		Raw:             canonical,
		ContentHash:     hex.EncodeToString(sum[:]),
	}, nil
}

// canonicalJSON re-marshals a payload so that map keys are ordered, producing a
// stable representation suitable for change detection hashing.
func canonicalJSON(raw json.RawMessage) ([]byte, error) {
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, err
	}
	return json.Marshal(v)
}
