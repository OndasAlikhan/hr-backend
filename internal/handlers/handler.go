package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"hr-backend/internal/auth"
	"hr-backend/internal/domain"
	"hr-backend/internal/usecase"
)

type UseCase interface {
	ListPublishedArticles(ctx context.Context, limit, offset int) ([]domain.ArticleWithAuthor, int, error)
	GetPublishedArticleBySlug(ctx context.Context, slug string) (domain.ArticleWithAuthor, error)
	GetAuthorByID(ctx context.Context, id string) (domain.User, error)
	ListAuthorPublishedArticles(ctx context.Context, authorID string, limit, offset int) ([]domain.ArticleWithAuthor, int, error)

	ListAdminArticles(ctx context.Context, p domain.Principal, status *domain.ArticleStatus, authorID *string, limit, offset int) ([]domain.Article, int, error)
	CreateArticle(ctx context.Context, p domain.Principal, in usecase.CreateArticleInput) (domain.Article, error)
	GetAdminArticle(ctx context.Context, p domain.Principal, id string) (domain.Article, error)
	UpdateArticle(ctx context.Context, p domain.Principal, id string, patch usecase.ArticlePatch) (domain.Article, error)
	PublishArticle(ctx context.Context, p domain.Principal, id string) (domain.Article, error)
	UnpublishArticle(ctx context.Context, p domain.Principal, id string) (domain.Article, error)
	ArchiveArticle(ctx context.Context, p domain.Principal, id string) (domain.Article, error)

	GetMyProfile(ctx context.Context, p domain.Principal) (domain.User, error)
	UpdateMyProfile(ctx context.Context, p domain.Principal, patch usecase.ProfilePatch) (domain.User, error)
	ListAuthors(ctx context.Context, limit, offset int) ([]domain.User, int, error)
	UpdateAuthorByID(ctx context.Context, id string, patch usecase.ProfilePatch) (domain.User, error)

	SyncVacancies(ctx context.Context) (domain.SyncResult, error)
	ListVacancies(ctx context.Context, limit, offset int) ([]domain.Vacancy, int, error)
}

type Handler struct {
	uc    UseCase
	authn *auth.Authenticator
}

func New(uc UseCase, authn *auth.Authenticator) *Handler {
	return &Handler{uc: uc, authn: authn}
}

func (h *Handler) health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// --- errors ---

type errorResponse struct {
	Error errorBody `json:"error"`
}

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type apiError struct {
	status  int
	code    string
	message string
}

var (
	errUnauthorized     = &apiError{http.StatusUnauthorized, "UNAUTHORIZED", "authentication required"}
	errForbidden        = &apiError{http.StatusForbidden, "FORBIDDEN", "operation not allowed for your role"}
	errNotFound         = &apiError{http.StatusNotFound, "NOT_FOUND", "resource not found"}
	errConflict         = &apiError{http.StatusConflict, "INVALID_STATUS_TRANSITION", "status transition not allowed"}
	errUnsupportedMedia = &apiError{http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE", "Content-Type must be application/json"}
	errUpstream         = &apiError{http.StatusBadGateway, "UPSTREAM_UNAVAILABLE", "upstream service unavailable"}
	errInternal         = &apiError{http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error"}
)

func errInvalidRequest(msg string) *apiError {
	return &apiError{http.StatusBadRequest, "INVALID_REQUEST", msg}
}

func errValidation(msg string) *apiError {
	return &apiError{http.StatusUnprocessableEntity, "VALIDATION_ERROR", msg}
}

func respond(c *gin.Context, e *apiError) {
	if e.status == http.StatusUnauthorized {
		c.Header("WWW-Authenticate", "Bearer")
	}
	c.AbortWithStatusJSON(e.status, errorResponse{Error: errorBody{Code: e.code, Message: e.message}})
}

func mapDomainError(err error) *apiError {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return errNotFound
	case errors.Is(err, domain.ErrForbidden):
		return errForbidden
	case errors.Is(err, domain.ErrInvalidStatusTransition):
		return errConflict
	case errors.Is(err, domain.ErrUpstreamUnavailable):
		return errUpstream
	default:
		log.Printf("internal error: %v", err)
		return errInternal
	}
}

// --- request parsing ---

func bindJSON(c *gin.Context, dst any) *apiError {
	if c.ContentType() != "application/json" {
		return errUnsupportedMedia
	}
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return errInvalidRequest("cannot read request body")
	}
	if len(bytes.TrimSpace(body)) == 0 {
		return errInvalidRequest("request body is required")
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		var syntaxErr *json.SyntaxError
		if errors.As(err, &syntaxErr) || errors.Is(err, io.ErrUnexpectedEOF) {
			return errInvalidRequest("malformed JSON")
		}
		return errValidation(err.Error())
	}
	return nil
}

type pageParams struct {
	page     int
	pageSize int
}

func (pp pageParams) limit() int  { return pp.pageSize }
func (pp pageParams) offset() int { return (pp.page - 1) * pp.pageSize }

func parsePage(c *gin.Context) (pageParams, *apiError) {
	pp := pageParams{page: 1, pageSize: 20}
	if v := c.Query("page"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			return pp, errInvalidRequest("invalid page")
		}
		pp.page = n
	}
	if v := c.Query("page_size"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 100 {
			return pp, errInvalidRequest("invalid page_size")
		}
		pp.pageSize = n
	}
	return pp, nil
}

// --- field validation helpers ---

func requireText(o optString, field string) (string, *apiError) {
	if !o.set || !o.valid || strings.TrimSpace(o.value) == "" {
		return "", errValidation(field + " is required and must not be blank")
	}
	return o.value, nil
}

// optionalURL validates an optString that may carry a URL. It returns a
// usecase field describing whether the value was set and its new value.
func optionalURL(o optString, field string) (usecase.FieldStr, *apiError) {
	if !o.set {
		return usecase.FieldStr{}, nil
	}
	if !o.valid {
		return usecase.FieldStr{Set: true}, nil
	}
	if !validURL(o.value) {
		return usecase.FieldStr{}, errValidation(field + " must be an absolute http or https URL")
	}
	v := o.value
	return usecase.FieldStr{Set: true, Value: &v}, nil
}

func validURL(s string) bool {
	u, err := url.Parse(s)
	if err != nil {
		return false
	}
	return (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

func fieldFromText(o optString) usecase.FieldStr {
	if !o.set {
		return usecase.FieldStr{}
	}
	if !o.valid {
		return usecase.FieldStr{Set: true}
	}
	v := o.value
	return usecase.FieldStr{Set: true, Value: &v}
}
