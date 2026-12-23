package user

import (
	"context"
	"strings"

	"github.com/gofiber/fiber/v3/log"
	"github.com/roledio/roled/auth/internal/configs"
	"github.com/roledio/roled/auth/internal/entities"
	"github.com/roledio/roled/auth/internal/errors"
	"github.com/roledio/roled/auth/internal/models"
	"github.com/roledio/roled/auth/internal/repositories"
	"github.com/roledio/roled/auth/internal/services/shared"
	pkgerrors "github.com/roledio/roled/auth/pkg/errors"
	"github.com/roledio/roled/auth/pkg/utils/idutil"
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

// accountUserProjectAssignment pairs a validated project membership with the
// role that should be assigned to it.
type accountUserProjectAssignment struct {
	project entities.UserProject
	roleID  string
}

func (s *service) validateAccountUserProjects(ctx context.Context, accountID string, inputs []models.AccountUserProjectInput, isActive bool) ([]accountUserProjectAssignment, error) {
	assignments := make([]accountUserProjectAssignment, 0, len(inputs))
	seen := make(map[string]bool, len(inputs))
	for _, input := range inputs {
		projectID := strings.TrimSpace(input.ProjectID)
		if projectID == "" || seen[projectID] {
			return nil, pkgerrors.ErrInvalidParams
		}
		seen[projectID] = true
		account, project, err := shared.ValidateProject(ctx, s.registry, projectID)
		if err != nil {
			return nil, err
		}
		if account.ID != accountID {
			return nil, pkgerrors.ErrInsufficientPermission
		}
		role, err := s.registry.RoleRepository().FindByIDAndProjectID(ctx, strings.TrimSpace(input.RoleID), project.ID)
		if err != nil {
			log.WithContext(ctx).Errorw("Failed to find role for account user project", "error", err, "role_id", input.RoleID, "project_id", project.ID)
			return nil, pkgerrors.ErrSystemError.WithError(err)
		}
		if role == nil {
			return nil, errors.ErrRoleNotFound
		}
		var externalUserID *string
		if external := strings.TrimSpace(input.ExternalUserID); external != "" {
			externalUserID = &external
		}
		assignments = append(assignments, accountUserProjectAssignment{
			project: entities.UserProject{
				ID:             idutil.NewID(),
				ProjectID:      project.ID,
				ExternalUserID: externalUserID,
				IsActive:       isActive,
			},
			roleID: role.ID,
		})
	}
	return assignments, nil
}

func (s *service) createAccountUserRoles(ctx context.Context, registry repositories.Registry, assignments []accountUserProjectAssignment) error {
	for _, assignment := range assignments {
		if assignment.roleID == "" {
			continue
		}
		if err := registry.UserRoleRepository().Create(ctx, &entities.UserRole{
			UserProjectID: assignment.project.ID,
			RoleID:        assignment.roleID,
		}); err != nil {
			return err
		}
	}
	return nil
}

func toUserProjects(assignments []accountUserProjectAssignment) []entities.UserProject {
	projects := make([]entities.UserProject, 0, len(assignments))
	for _, assignment := range assignments {
		projects = append(projects, assignment.project)
	}
	return projects
}
