package domain

import "time"

type Article struct {
	ID        int64     `db:"id" json:"id"`
	Title     string    `db:"title" json:"title" binding:"required"`
	Content   string    `db:"content" json:"content" binding:"required"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
	UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
}
