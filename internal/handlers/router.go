package handlers

import (
	"github.com/gin-gonic/gin"

	"hr-backend/internal/domain"
)

func (h *Handler) Router() *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	r.GET("/health", h.health)
	r.GET("/swagger", h.swaggerUI)
	r.GET("/openapi.yaml", h.openAPISpec)

	r.GET("/articles", h.listPublicArticles)
	r.GET("/articles/:slug", h.getPublicArticle)
	r.GET("/authors/:id", h.getPublicAuthor)
	r.GET("/authors/:id/articles", h.listPublicAuthorArticles)

	both := []domain.Role{domain.RoleAuthor, domain.RoleSuperAdmin}

	admin := r.Group("/admin", h.authMiddleware())
	{
		admin.GET("/articles", h.requireRole(both...), h.listAdminArticles)
		admin.POST("/articles", h.requireRole(both...), h.createArticle)
		admin.GET("/articles/:id", h.requireRole(both...), h.getAdminArticle)
		admin.PATCH("/articles/:id", h.requireRole(both...), h.updateArticle)
		admin.POST("/articles/:id/publish", h.requireRole(both...), h.publishArticle)
		admin.POST("/articles/:id/unpublish", h.requireRole(both...), h.unpublishArticle)
		admin.POST("/articles/:id/archive", h.requireRole(both...), h.archiveArticle)

		admin.GET("/authors/me", h.requireRole(both...), h.getMyProfile)
		admin.PATCH("/authors/me", h.requireRole(both...), h.updateMyProfile)
		admin.GET("/authors", h.requireRole(domain.RoleSuperAdmin), h.listAuthors)
		admin.GET("/authors/:id", h.requireRole(domain.RoleSuperAdmin), h.getAuthor)
		admin.PATCH("/authors/:id", h.requireRole(domain.RoleSuperAdmin), h.updateAuthor)

		admin.POST("/vacancies/sync", h.requireRole(domain.RoleSuperAdmin), h.syncVacancies)
		admin.GET("/vacancies", h.requireRole(domain.RoleSuperAdmin), h.listVacancies)
	}

	return r
}
