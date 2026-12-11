package domain

type Role string

const (
	RoleAuthor     Role = "author"
	RoleSuperAdmin Role = "super-admin"
)

type Principal struct {
	KeycloakUserID string
	Roles          []Role
}

func (p Principal) HasRole(r Role) bool {
	for _, role := range p.Roles {
		if role == r {
			return true
		}
	}
	return false
}

func (p Principal) IsSuperAdmin() bool {
	return p.HasRole(RoleSuperAdmin)
}

func (p Principal) HasAnyRole(roles ...Role) bool {
	for _, r := range roles {
		if p.HasRole(r) {
			return true
		}
	}
	return false
}
