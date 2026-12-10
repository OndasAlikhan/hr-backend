package handlers

import "github.com/gin-gonic/gin"

func (h *Handler) Router() *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	r.GET("/health", h.health)
	r.GET("/swagger", h.swaggerUI)
	r.GET("/openapi.yaml", h.openAPISpec)

	api := r.Group("/api/v1")
	{
		api.POST("/users", h.createUser)
		api.GET("/users", h.listUsers)

		api.POST("/articles", h.createArticle)
		api.GET("/articles", h.listArticles)
		api.GET("/articles/:id", h.getArticle)
		api.PUT("/articles/:id", h.updateArticle)
		api.DELETE("/articles/:id", h.deleteArticle)
	}

	return r
}
