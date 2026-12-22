package interfaces

import (
	"context"

	"github.com/roledio/roled/auth/internal/entities"
)

type UserProjectRepository interface {
	Create(ctx context.Context, userProject *entities.UserProject) error
	FindByProjectIDAndUserID(ctx context.Context, projectID, userID string) (*entities.UserProject, error)
	Update(ctx context.Context, userProject *entities.UserProject) (int, error)
	DeleteByProjectIDAndUserID(ctx context.Context, projectID, userID string) (int, error)
	CountByUserID(ctx context.Context, userID string) (int, error)
}
