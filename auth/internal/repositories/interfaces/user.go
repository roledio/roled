package interfaces

import (
	"context"

	"github.com/roledio/roled/auth/internal/entities"
)

type UserRepository interface {
	FindByAccountIDAndEmail(ctx context.Context, accountID, email string) (*entities.User, error)
	Create(ctx context.Context, user *entities.User) error
	FindByID(ctx context.Context, id string) (*entities.User, error)
	FindByIDAndAccountID(ctx context.Context, id string, accountID string) (*entities.User, error)
	SetEmailVerified(ctx context.Context, userID string) (int, error)
	UpdatePassword(ctx context.Context, userID, passwordHash string) (int, error)
	Update(ctx context.Context, user *entities.User) (int, error)
	DeleteByID(ctx context.Context, userID string) (int, error)
	DeleteByAccountID(ctx context.Context, accountID string) (int, error)
}
