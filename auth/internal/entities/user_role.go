package entities

import (
	"time"
)

type UserRole struct {
	CreatedAt     time.Time `db:"created_at"`
	UserProjectID string    `db:"user_project_id"`
	RoleID        string    `db:"role_id"`
}
