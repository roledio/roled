package interfaces

import (
	"context"

	"github.com/roledio/roled/auth/internal/entities"
	"github.com/roledio/roled/auth/internal/models"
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

	// Account-scoped user queries. These resolve users belonging to an
	// account together with their project memberships and assigned roles.
	FindAccountUsers(ctx context.Context, accountID string, req *models.GetUsersRequest) ([]models.UserDetails, int, error)
	FindAccountUser(ctx context.Context, accountID, userID string) (*models.UserDetails, error)
	CreateAccountUser(ctx context.Context, user *entities.User, projects []entities.UserProject) error
	ReplaceAccountUser(ctx context.Context, user *entities.User, projects []entities.UserProject) error
	DeleteAccountUser(ctx context.Context, accountID, userID string) (int, error)
}
