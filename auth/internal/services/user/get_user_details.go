package user

import (
	"context"

	"github.com/gofiber/fiber/v3/log"
	"github.com/roledio/roled/auth/internal/errors"
	"github.com/roledio/roled/auth/internal/models"
	"github.com/roledio/roled/auth/internal/utils/contextutil"
	pkgerrors "github.com/roledio/roled/auth/pkg/errors"
)

func (s *service) GetUserDetails(ctx context.Context, req *models.GetUserDetailsRequest) (*models.UserDetails, error) {
	account := contextutil.GetAccount(ctx)
	if account == nil {
		return nil, errors.ErrCtxAccountNotFound
	}
	user, err := s.registry.UserRepository().FindAccountUser(ctx, account.ID, req.UserID)
	if err != nil {
		log.WithContext(ctx).Errorw("Failed to find account user", "error", err, "account_id", account.ID, "user_id", req.UserID)
		return nil, pkgerrors.ErrSystemError.WithError(err)
	}
	if user == nil {
		return nil, errors.ErrUserNotFound
	}
	return user, nil
}
