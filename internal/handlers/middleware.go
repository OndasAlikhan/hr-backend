package handlers

import (
	"github.com/gin-gonic/gin"

	"hr-backend/internal/domain"
)

const principalKey = "principal"

func (h *Handler) authMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		p, err := h.authn.Authenticate(c.Request.Context(), c.GetHeader("Authorization"))
		if err != nil {
			respond(c, errUnauthorized)
			return
		}
		c.Set(principalKey, p)
		c.Next()
	}
}

func (h *Handler) requireRole(roles ...domain.Role) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !mustPrincipal(c).HasAnyRole(roles...) {
			respond(c, errForbidden)
			return
		}
		c.Next()
	}
}

func mustPrincipal(c *gin.Context) domain.Principal {
	return c.MustGet(principalKey).(domain.Principal)
}
