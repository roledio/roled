package user

import (
	"context"
	"database/sql"
	stderrors "errors"
	"strings"

	"github.com/gofiber/fiber/v3/log"
	"github.com/roledio/roled/auth/internal/entities"
	"github.com/roledio/roled/auth/internal/errors"
	"github.com/roledio/roled/auth/internal/models"
	"github.com/roledio/roled/auth/internal/repositories"
	"github.com/roledio/roled/auth/internal/utils/contextutil"
	pkgerrors "github.com/roledio/roled/auth/pkg/errors"
	"github.com/roledio/roled/auth/pkg/utils/passwordutil"
)

func (s *service) UpdateUser(ctx context.Context, req *models.UpdateUserRequest) (*models.UserDetails, error) {
	account := contextutil.GetAccount(ctx)
	if account == nil {
		return nil, errors.ErrCtxAccountNotFound
	}

	existing, err := s.registry.UserRepository().FindAccountUser(ctx, account.ID, req.UserID)
	if err != nil {
		log.WithContext(ctx).Errorw("Failed to find account user for update", "error", err, "account_id", account.ID, "user_id", req.UserID)
		return nil, pkgerrors.ErrSystemError.WithError(err)
	}
	if existing == nil {
		return nil, errors.ErrUserNotFound
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	if existing.Email == nil || *existing.Email != email {
		duplicate, err := s.registry.UserRepository().FindByAccountIDAndEmail(ctx, account.ID, email)
		if err != nil {
			log.WithContext(ctx).Errorw("Failed to check existing account user email", "error", err, "account_id", account.ID)
			return nil, pkgerrors.ErrSystemError.WithError(err)
		}
		if duplicate != nil && duplicate.ID != req.UserID {
			return nil, errors.ErrUserEmailAlreadyUsed
		}
	}

	var passwordHash *string
	if req.Password != "" {
		hash, err := passwordutil.HashPassword(req.Password)
		if err != nil {
			return nil, pkgerrors.ErrSystemError.WithError(err)
		}
		passwordHash = &hash
	} else {
		entity, err := s.registry.UserRepository().FindByIDAndAccountID(ctx, req.UserID, account.ID)
		if err != nil {
			log.WithContext(ctx).Errorw("Failed to find user entity for update", "error", err, "user_id", req.UserID)
			return nil, pkgerrors.ErrSystemError.WithError(err)
		}
		if entity != nil {
			passwordHash = entity.PasswordHash
		}
	}

	isActive := req.IsActive != nil && *req.IsActive
	var avatarURL *string
	if avatar := strings.TrimSpace(req.AvatarURL); avatar != "" {
		avatarURL = &avatar
	}
	user := &entities.User{
		ID:           req.UserID,
		AccountID:    account.ID,
		Email:        &email,
		PasswordHash: passwordHash,
		DisplayName:  strings.TrimSpace(req.DisplayName),
		AvatarURL:    avatarURL,
		IsActive:     isActive,
	}

	assignments, err := s.validateAccountUserProjects(ctx, account.ID, req.Projects, isActive)
	if err != nil {
		return nil, err
	}

	if err = s.registry.Tx(func(registry repositories.Registry) error {
		if err := registry.UserRepository().ReplaceAccountUser(ctx, user, toUserProjects(assignments)); err != nil {
			return err
		}
		return s.createAccountUserRoles(ctx, registry, assignments)
	}); err != nil {
		if stderrors.Is(err, sql.ErrNoRows) {
			return nil, errors.ErrUserNotFound
		}
		log.WithContext(ctx).Errorw("Failed to update account user", "error", err, "account_id", account.ID, "user_id", req.UserID)
		return nil, pkgerrors.ErrSystemError.WithError(err)
	}

	return s.registry.UserRepository().FindAccountUser(ctx, account.ID, req.UserID)
}
