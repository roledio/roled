package projectuser

import (
	"context"

	"github.com/gofiber/fiber/v3/log"
	"github.com/roledio/roled/auth/internal/errors"
	"github.com/roledio/roled/auth/internal/models"
	"github.com/roledio/roled/auth/internal/repositories"
	"github.com/roledio/roled/auth/internal/services/shared"
	pkgerrors "github.com/roledio/roled/auth/pkg/errors"
)

func (s *service) DeleteUser(ctx context.Context, req *models.DeleteProjectUserRequest) error {
	account, project, err := shared.ValidateProject(ctx, s.registry, req.ProjectID)
	if err != nil {
		return err
	}

	if project.IsSystem {
		// System project users cannot be deleted
		log.WithContext(ctx).Errorw("Deleting system project users are not allowed")
		return pkgerrors.ErrOperationNotAvailable
	}

	userRepo := s.registry.UserRepository()
	user, err := userRepo.FindByIDAndAccountID(ctx, req.UserID, account.ID)
	if err != nil {
		log.WithContext(ctx).Errorw("Failed to find user by ID and account ID", "error", err)
		return pkgerrors.ErrSystemError.WithError(err)
	}
	if user == nil {
		log.WithContext(ctx).Errorw("User not found by ID and account ID",
			"user_id", req.UserID,
			"project_id", project.ID)
		return errors.ErrUserNotFound
	}

	// The user must be a member of this project
	userProjectRepo := s.registry.UserProjectRepository()
	userProject, err := userProjectRepo.FindByProjectIDAndUserID(ctx, project.ID, user.ID)
	if err != nil {
		log.WithContext(ctx).Errorw("Failed to find user project", "error", err)
		return pkgerrors.ErrSystemError.WithError(err)
	}
	if userProject == nil {
		log.WithContext(ctx).Errorw("User is not a member of the project",
			"user_id", req.UserID,
			"project_id", project.ID)
		return errors.ErrUserNotFound
	}

	err = s.registry.Tx(func(registry repositories.Registry) error {
		// 1. Delete access tokens associated with the user in this project
		_, err = registry.AccessTokenRepository().DeleteByUserIDAndProjectID(ctx, user.ID, project.ID)
		if err != nil {
			log.WithContext(ctx).Errorw("Failed to delete access tokens by user ID and project ID", "error", err, "user_id", user.ID, "project_id", project.ID)
			return pkgerrors.ErrSystemError.WithError(err)
		}

		// 2. Delete user role associations for this project membership
		_, err = registry.UserRoleRepository().DeleteByUserProjectID(ctx, userProject.ID)
		if err != nil {
			log.WithContext(ctx).Errorw("Failed to delete user roles by user project ID", "error", err, "user_project_id", userProject.ID)
			return pkgerrors.ErrSystemError.WithError(err)
		}

		// 3. Remove the project membership
		_, err = registry.UserProjectRepository().DeleteByProjectIDAndUserID(ctx, project.ID, user.ID)
		if err != nil {
			log.WithContext(ctx).Errorw("Failed to delete user project", "error", err, "user_id", user.ID, "project_id", project.ID)
			return pkgerrors.ErrSystemError.WithError(err)
		}

		// 4. Delete the user record only when it has no remaining project memberships
		remaining, err := registry.UserProjectRepository().CountByUserID(ctx, user.ID)
		if err != nil {
			log.WithContext(ctx).Errorw("Failed to count user projects", "error", err, "user_id", user.ID)
			return pkgerrors.ErrSystemError.WithError(err)
		}
		if remaining == 0 {
			affected, err := registry.UserRepository().DeleteByID(ctx, user.ID)
			if err != nil {
				log.WithContext(ctx).Errorw("Failed to delete user", "error", err, "user_id", user.ID)
				return pkgerrors.ErrSystemError.WithError(err)
			}
			if affected == 0 {
				log.WithContext(ctx).Errorw("No rows affected when deleting user", "user_id", user.ID)
				return errors.ErrUserNotFound
			}
		}

		return nil
	})

	if err == nil {
		// Invalidate cache after successful deletion
		shared.InvalidateUserCache(ctx, s.redisService, user, &shared.OldUserCacheKeyParts{
			Email:          user.Email,
			ExternalUserID: userProject.ExternalUserID,
		})
	}

	return err
}
