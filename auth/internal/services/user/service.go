package user

import (
	"context"

	"github.com/roledio/roled/auth/internal/configs"
	"github.com/roledio/roled/auth/internal/entities"
	"github.com/roledio/roled/auth/internal/models"
	"github.com/roledio/roled/auth/internal/repositories"
)

type Service interface {
	GetUsers(ctx context.Context, req *models.GetUsersRequest) ([]models.UserDetails, int, error)
	GetUserDetails(ctx context.Context, req *models.GetUserDetailsRequest) (*models.UserDetails, error)
	CreateUser(ctx context.Context, req *models.CreateUserRequest) (*models.UserDetails, error)
	UpdateUser(ctx context.Context, req *models.UpdateUserRequest) (*models.UserDetails, error)
	DeleteUser(ctx context.Context, req *models.GetUserDetailsRequest) error
}

type service struct {
	defaultConfig *configs.DefaultConfig
	registry      repositories.Registry
}

func NewService(defaultConfig *configs.DefaultConfig, registry repositories.Registry) Service {
	return &service{
		defaultConfig: defaultConfig,
		registry:      registry,
	}
}

func (s *service) validateAccountUserProjects(ctx context.Context, accountID string, inputs []models.AccountUserProjectInput, isActive bool) ([]entities.UserProject, error) {
	// projects := make([]entities.UserProject, 0, len(inputs))
	// seen := map[string]bool{}
	// for _, input := range inputs {
	// 	if seen[input.ProjectID] {
	// 		return nil, pkgerrors.ErrInvalidParams
	// 	}
	// 	seen[input.ProjectID] = true
	// 	account, project, err := shared.ValidateProject(ctx, s.registry, input.ProjectID)
	// 	if err != nil {
	// 		return nil, err
	// 	}
	// 	if account.ID != accountID {
	// 		return nil, pkgerrors.ErrInsufficientPermission
	// 	}
	// 	role, err := s.registry.RoleRepository().FindByIDAndProjectID(ctx, input.RoleID, project.ID)
	// 	if err != nil {
	// 		return nil, pkgerrors.ErrSystemError.WithError(err)
	// 	}
	// 	if role == nil {
	// 		return nil, domainerrors.ErrRoleNotFound
	// 	}
	// 	external := strings.TrimSpace(input.ExternalUserID)
	// 	var ext *string
	// 	if external != "" {
	// 		ext = &external
	// 	}
	// 	projects = append(projects, entities.UserProject{ID: idutil.NewID(), ProjectID: project.ID, ExternalUserID: ext, IsActive: isActive, RoleID: role.ID})
	// }
	// return projects, nil
	return nil, nil
}
