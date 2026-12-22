package interfaces

import (
	"context"

	"github.com/roledio/roled/auth/internal/entities"
	"github.com/roledio/roled/auth/internal/models"
)

type UserProjectRepository interface {
	Create(ctx context.Context, userProject *entities.UserProject) error
	FindByProjectIDAndUserID(ctx context.Context, projectID, userID string) (*entities.UserProject, error)
	Update(ctx context.Context, userProject *entities.UserProject) (int, error)
	DeleteByProjectIDAndUserID(ctx context.Context, projectID, userID string) (int, error)
	CountByUserID(ctx context.Context, userID string) (int, error)

	// Project-scoped user queries. These resolve users through their
	// user_projects membership in the given project.
	Count(ctx context.Context, req *models.GetProjectUsersRequest) (int, error)
	FindAll(ctx context.Context, req *models.GetProjectUsersRequest) ([]UserAndRole, error)
	FindByProjectIDAndExternalUserID(ctx context.Context, projectID, externalUserID string) (*entities.User, error)
	FindByProjectIDAndExternalUserIDJoinRole(ctx context.Context, projectID, externalUserID string) (*UserAndRole, error)
	FindByIDAndProjectID(ctx context.Context, id string, projectID string) (*entities.User, error)
	FindByIDAndProjectIDJoinRole(ctx context.Context, userID, projectID string) (*UserAndRole, error)
	DeleteByProjectID(ctx context.Context, projectID string) (int, error)
}

// UserAndRole is a user row resolved through a project membership,
// including the membership's project fields and assigned role.
type UserAndRole struct {
	entities.User
	ProjectID string `db:"project_id"`
	RoleID    string `db:"role_id"`
	RoleName  string `db:"role_name"`
}
