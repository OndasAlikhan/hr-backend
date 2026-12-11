package auth

import (
	"context"
	"strings"

	"hr-backend/internal/domain"
)

type Authenticator struct {
	validator Validator
	clientID  string
}

func NewAuthenticator(validator Validator, clientID string) *Authenticator {
	return &Authenticator{validator: validator, clientID: clientID}
}

// Authenticate validates the Authorization header value and returns the
// principal derived from the token. Any failure returns an error so the
// caller responds with 401.
func (a *Authenticator) Authenticate(ctx context.Context, authHeader string) (domain.Principal, error) {
	token, ok := bearerToken(authHeader)
	if !ok {
		return domain.Principal{}, ErrInvalidToken
	}

	claims, err := a.validator.Validate(ctx, token)
	if err != nil {
		return domain.Principal{}, err
	}
	if !domain.IsUUID(claims.Subject) {
		return domain.Principal{}, ErrInvalidToken
	}

	return domain.Principal{
		KeycloakUserID: claims.Subject,
		Roles:          mapRoles(claims.RolesFor(a.clientID)),
	}, nil
}

func bearerToken(header string) (string, bool) {
	const prefix = "Bearer "
	if len(header) <= len(prefix) || !strings.EqualFold(header[:len(prefix)], prefix) {
		return "", false
	}
	token := strings.TrimSpace(header[len(prefix):])
	if token == "" {
		return "", false
	}
	return token, true
}

func mapRoles(raw []string) []domain.Role {
	var roles []domain.Role
	for _, r := range raw {
		switch domain.Role(r) {
		case domain.RoleAuthor:
			roles = append(roles, domain.RoleAuthor)
		case domain.RoleSuperAdmin:
			roles = append(roles, domain.RoleSuperAdmin)
		}
	}
	return roles
}
