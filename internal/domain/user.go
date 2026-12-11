package domain

import "time"

type User struct {
	ID             string    `db:"id"`
	KeycloakUserID string    `db:"keycloak_user_id"`
	FullName       *string   `db:"full_name"`
	Position       *string   `db:"position"`
	AvatarURL      *string   `db:"avatar_url"`
	Bio            *string   `db:"bio"`
	CreatedAt      time.Time `db:"created_at"`
	UpdatedAt      time.Time `db:"updated_at"`
}
