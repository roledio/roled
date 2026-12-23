package user

import (
	"context"
	"strings"

	"github.com/gofiber/fiber/v3/log"
	"github.com/roledio/roled/auth/internal/entities"
	"github.com/roledio/roled/auth/internal/errors"
	"github.com/roledio/roled/auth/internal/models"
	"github.com/roledio/roled/auth/internal/repositories"
	"github.com/roledio/roled/auth/internal/utils/contextutil"
	pkgerrors "github.com/roledio/roled/auth/pkg/errors"
	"github.com/roledio/roled/auth/pkg/utils/idutil"
	"github.com/roledio/roled/auth/pkg/utils/passwordutil"
)

func (s *service) CreateUser(ctx context.Context, req *models.CreateUserRequest) (*models.UserDetails, error) {
	account := contextutil.GetAccount(ctx)
	if account == nil {
		return nil, errors.ErrCtxAccountNotFound
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	existing, err := s.registry.UserRepository().FindByAccountIDAndEmail(ctx, account.ID, email)
	if err != nil {
		log.WithContext(ctx).Errorw("Failed to check existing account user email", "error", err, "account_id", account.ID)
		return nil, pkgerrors.ErrSystemError.WithError(err)
	}
	if existing != nil {
		return nil, errors.ErrUserEmailAlreadyUsed
	}

	passwordHash, err := passwordutil.HashPassword(req.Password)
	if err != nil {
		return nil, pkgerrors.ErrSystemError.WithError(err)
	}

	isActive := req.IsActive != nil && *req.IsActive
	var avatarURL *string
	if avatar := strings.TrimSpace(req.AvatarURL); avatar != "" {
		avatarURL = &avatar
	}
	user := &entities.User{
		ID:           idutil.NewID(),
		AccountID:    account.ID,
		Email:        &email,
		PasswordHash: &passwordHash,
		DisplayName:  strings.TrimSpace(req.DisplayName),
		AvatarURL:    avatarURL,
		IsActive:     isActive,
	}

	assignments, err := s.validateAccountUserProjects(ctx, account.ID, req.Projects, isActive)
	if err != nil {
		return nil, err
	}

	if err = s.registry.Tx(func(registry repositories.Registry) error {
		if err := registry.UserRepository().CreateAccountUser(ctx, user, toUserProjects(assignments)); err != nil {
			return err
		}
		return s.createAccountUserRoles(ctx, registry, assignments)
	}); err != nil {
		log.WithContext(ctx).Errorw("Failed to create account user", "error", err, "account_id", account.ID)
		return nil, pkgerrors.ErrSystemError.WithError(err)
	}

	return s.registry.UserRepository().FindAccountUser(ctx, account.ID, user.ID)
}
