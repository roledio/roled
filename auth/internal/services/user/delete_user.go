package user

import (
	"context"

	"github.com/gofiber/fiber/v3/log"
	"github.com/roledio/roled/auth/internal/errors"
	"github.com/roledio/roled/auth/internal/models"
	"github.com/roledio/roled/auth/internal/utils/contextutil"
	pkgerrors "github.com/roledio/roled/auth/pkg/errors"
)

func (s *service) DeleteUser(ctx context.Context, req *models.GetUserDetailsRequest) error {
	account := contextutil.GetAccount(ctx)
	if account == nil {
		return errors.ErrCtxAccountNotFound
	}
	n, err := s.registry.UserRepository().DeleteAccountUser(ctx, account.ID, req.UserID)
	if err != nil {
		log.WithContext(ctx).Errorw("Failed to delete account user", "error", err, "account_id", account.ID, "user_id", req.UserID)
		return pkgerrors.ErrSystemError.WithError(err)
	}
	if n < 0 {
		return errors.ErrUserHasProjects
	}
	if n == 0 {
		return errors.ErrUserNotFound
	}
	return nil
}
