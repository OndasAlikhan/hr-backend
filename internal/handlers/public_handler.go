package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"hr-backend/internal/domain"
)

func (h *Handler) listPublicArticles(c *gin.Context) {
	pp, apiErr := parsePage(c)
	if apiErr != nil {
		respond(c, apiErr)
		return
	}
	articles, total, err := h.uc.ListPublishedArticles(c.Request.Context(), pp.limit(), pp.offset())
	if err != nil {
		respond(c, mapDomainError(err))
		return
	}
	items := make([]publicArticleSummary, 0, len(articles))
	for _, a := range articles {
		items = append(items, toPublicArticleSummary(a))
	}
	c.JSON(http.StatusOK, newPage(items, pp, total))
}

func (h *Handler) getPublicArticle(c *gin.Context) {
	a, err := h.uc.GetPublishedArticleBySlug(c.Request.Context(), c.Param("slug"))
	if err != nil {
		respond(c, mapDomainError(err))
		return
	}
	c.JSON(http.StatusOK, toPublicArticle(a))
}

func (h *Handler) getPublicAuthor(c *gin.Context) {
	id := c.Param("id")
	if !domain.IsUUID(id) {
		respond(c, errInvalidRequest("invalid author id"))
		return
	}
	u, err := h.uc.GetAuthorByID(c.Request.Context(), id)
	if err != nil {
		respond(c, mapDomainError(err))
		return
	}
	c.JSON(http.StatusOK, toAuthorProfile(u))
}

func (h *Handler) listPublicAuthorArticles(c *gin.Context) {
	id := c.Param("id")
	if !domain.IsUUID(id) {
		respond(c, errInvalidRequest("invalid author id"))
		return
	}
	pp, apiErr := parsePage(c)
	if apiErr != nil {
		respond(c, apiErr)
		return
	}
	articles, total, err := h.uc.ListAuthorPublishedArticles(c.Request.Context(), id, pp.limit(), pp.offset())
	if err != nil {
		respond(c, mapDomainError(err))
		return
	}
	items := make([]publicArticleSummary, 0, len(articles))
	for _, a := range articles {
		items = append(items, toPublicArticleSummary(a))
	}
	c.JSON(http.StatusOK, newPage(items, pp, total))
}
