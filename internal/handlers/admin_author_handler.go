package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"hr-backend/internal/domain"
	"hr-backend/internal/usecase"
)

func (h *Handler) getMyProfile(c *gin.Context) {
	u, err := h.uc.GetMyProfile(c.Request.Context(), mustPrincipal(c))
	if err != nil {
		respond(c, mapDomainError(err))
		return
	}
	c.JSON(http.StatusOK, toAuthorProfile(u))
}

func (h *Handler) updateMyProfile(c *gin.Context) {
	patch, apiErr := bindProfilePatch(c)
	if apiErr != nil {
		respond(c, apiErr)
		return
	}
	u, err := h.uc.UpdateMyProfile(c.Request.Context(), mustPrincipal(c), patch)
	if err != nil {
		respond(c, mapDomainError(err))
		return
	}
	c.JSON(http.StatusOK, toAuthorProfile(u))
}

func (h *Handler) listAuthors(c *gin.Context) {
	pp, apiErr := parsePage(c)
	if apiErr != nil {
		respond(c, apiErr)
		return
	}
	users, total, err := h.uc.ListAuthors(c.Request.Context(), pp.limit(), pp.offset())
	if err != nil {
		respond(c, mapDomainError(err))
		return
	}
	items := make([]authorSummary, 0, len(users))
	for _, u := range users {
		items = append(items, toAuthorSummary(u))
	}
	c.JSON(http.StatusOK, newPage(items, pp, total))
}

func (h *Handler) getAuthor(c *gin.Context) {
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

func (h *Handler) updateAuthor(c *gin.Context) {
	id := c.Param("id")
	if !domain.IsUUID(id) {
		respond(c, errInvalidRequest("invalid author id"))
		return
	}
	patch, apiErr := bindProfilePatch(c)
	if apiErr != nil {
		respond(c, apiErr)
		return
	}
	u, err := h.uc.UpdateAuthorByID(c.Request.Context(), id, patch)
	if err != nil {
		respond(c, mapDomainError(err))
		return
	}
	c.JSON(http.StatusOK, toAuthorProfile(u))
}

func bindProfilePatch(c *gin.Context) (usecase.ProfilePatch, *apiError) {
	var req updateProfileReq
	if apiErr := bindJSON(c, &req); apiErr != nil {
		return usecase.ProfilePatch{}, apiErr
	}
	if !req.FullName.set && !req.AvatarURL.set && !req.Position.set && !req.Bio.set {
		return usecase.ProfilePatch{}, errValidation("at least one field is required")
	}
	avatar, apiErr := optionalURL(req.AvatarURL, "avatar_url")
	if apiErr != nil {
		return usecase.ProfilePatch{}, apiErr
	}
	return usecase.ProfilePatch{
		FullName:  fieldFromText(req.FullName),
		AvatarURL: avatar,
		Position:  fieldFromText(req.Position),
		Bio:       fieldFromText(req.Bio),
	}, nil
}
