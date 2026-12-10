package handlers

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"hr-backend/internal/domain"
)

//go:generate moq -rm -out usecase_mock.go . UseCase
type UseCase interface {
	CreateUser(ctx context.Context, u domain.User) (int64, error)
	ListUsers(ctx context.Context) ([]domain.User, error)

	CreateArticle(ctx context.Context, a domain.Article) (int64, error)
	GetArticle(ctx context.Context, id int64) (domain.Article, error)
	ListArticles(ctx context.Context) ([]domain.Article, error)
	UpdateArticle(ctx context.Context, a domain.Article) error
	DeleteArticle(ctx context.Context, id int64) error
}

type Handler struct {
	uc UseCase
}

func New(uc UseCase) *Handler {
	return &Handler{uc: uc}
}

func (h *Handler) health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *Handler) createUser(c *gin.Context) {
	var req domain.User
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	id, err := h.uc.CreateUser(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": id})
}

func (h *Handler) listUsers(c *gin.Context) {
	users, err := h.uc.ListUsers(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, users)
}
