package entities

import "time"

type UserProject struct {
	ID             string    `db:"id"`
	CreatedAt      time.Time `db:"created_at"`
	UserID         string    `db:"user_id"`
	ProjectID      string    `db:"project_id"`
	ExternalUserID *string   `db:"external_user_id"`
	IsActive       bool      `db:"is_active"`
}
