package handlers

import (
	"context"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"hr-backend/internal/domain"
	"hr-backend/internal/usecase"
)

func (h *Handler) listAdminArticles(c *gin.Context) {
	pp, apiErr := parsePage(c)
	if apiErr != nil {
		respond(c, apiErr)
		return
	}

	var statusPtr *domain.ArticleStatus
	if v := c.Query("status"); v != "" {
		s := domain.ArticleStatus(v)
		if !s.Valid() {
			respond(c, errInvalidRequest("invalid status"))
			return
		}
		statusPtr = &s
	}

	var authorPtr *string
	if v := c.Query("author_id"); v != "" {
		if !domain.IsUUID(v) {
			respond(c, errInvalidRequest("invalid author_id"))
			return
		}
		authorPtr = &v
	}

	articles, total, err := h.uc.ListAdminArticles(c.Request.Context(), mustPrincipal(c), statusPtr, authorPtr, pp.limit(), pp.offset())
	if err != nil {
		respond(c, mapDomainError(err))
		return
	}
	items := make([]adminArticleSummary, 0, len(articles))
	for _, a := range articles {
		items = append(items, toAdminArticleSummary(a))
	}
	c.JSON(http.StatusOK, newPage(items, pp, total))
}

func (h *Handler) createArticle(c *gin.Context) {
	var req createArticleReq
	if apiErr := bindJSON(c, &req); apiErr != nil {
		respond(c, apiErr)
		return
	}

	title, apiErr := requireText(req.Title, "title")
	if apiErr != nil {
		respond(c, apiErr)
		return
	}
	content, apiErr := requireText(req.Content, "content")
	if apiErr != nil {
		respond(c, apiErr)
		return
	}
	cover, apiErr := optionalURL(req.CoverURL, "cover_url")
	if apiErr != nil {
		respond(c, apiErr)
		return
	}

	article, err := h.uc.CreateArticle(c.Request.Context(), mustPrincipal(c), usecase.CreateArticleInput{
		Title:    title,
		Content:  content,
		CoverURL: cover.Value,
	})
	if err != nil {
		respond(c, mapDomainError(err))
		return
	}
	c.Header("Location", "/admin/articles/"+article.ID)
	c.JSON(http.StatusCreated, toAdminArticle(article))
}

func (h *Handler) getAdminArticle(c *gin.Context) {
	id := c.Param("id")
	if !domain.IsUUID(id) {
		respond(c, errInvalidRequest("invalid article id"))
		return
	}
	article, err := h.uc.GetAdminArticle(c.Request.Context(), mustPrincipal(c), id)
	if err != nil {
		respond(c, mapDomainError(err))
		return
	}
	c.JSON(http.StatusOK, toAdminArticle(article))
}

func (h *Handler) updateArticle(c *gin.Context) {
	id := c.Param("id")
	if !domain.IsUUID(id) {
		respond(c, errInvalidRequest("invalid article id"))
		return
	}

	var req updateArticleReq
	if apiErr := bindJSON(c, &req); apiErr != nil {
		respond(c, apiErr)
		return
	}
	if !req.Title.set && !req.Content.set && !req.CoverURL.set {
		respond(c, errValidation("at least one field is required"))
		return
	}

	title, apiErr := patchText(req.Title, "title")
	if apiErr != nil {
		respond(c, apiErr)
		return
	}
	content, apiErr := patchText(req.Content, "content")
	if apiErr != nil {
		respond(c, apiErr)
		return
	}
	cover, apiErr := optionalURL(req.CoverURL, "cover_url")
	if apiErr != nil {
		respond(c, apiErr)
		return
	}

	article, err := h.uc.UpdateArticle(c.Request.Context(), mustPrincipal(c), id, usecase.ArticlePatch{
		Title:    title,
		Content:  content,
		CoverURL: cover,
	})
	if err != nil {
		respond(c, mapDomainError(err))
		return
	}
	c.JSON(http.StatusOK, toAdminArticle(article))
}

func (h *Handler) publishArticle(c *gin.Context) {
	h.transition(c, h.uc.PublishArticle)
}

func (h *Handler) unpublishArticle(c *gin.Context) {
	h.transition(c, h.uc.UnpublishArticle)
}

func (h *Handler) archiveArticle(c *gin.Context) {
	h.transition(c, h.uc.ArchiveArticle)
}

func (h *Handler) transition(c *gin.Context, fn func(context.Context, domain.Principal, string) (domain.Article, error)) {
	id := c.Param("id")
	if !domain.IsUUID(id) {
		respond(c, errInvalidRequest("invalid article id"))
		return
	}
	article, err := fn(c.Request.Context(), mustPrincipal(c), id)
	if err != nil {
		respond(c, mapDomainError(err))
		return
	}
	c.JSON(http.StatusOK, toAdminArticle(article))
}

func patchText(o optString, field string) (usecase.FieldStr, *apiError) {
	if !o.set {
		return usecase.FieldStr{}, nil
	}
	if !o.valid || strings.TrimSpace(o.value) == "" {
		return usecase.FieldStr{}, errValidation(field + " must not be null or blank")
	}
	v := o.value
	return usecase.FieldStr{Set: true, Value: &v}, nil
}
