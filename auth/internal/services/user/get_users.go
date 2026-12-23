package user

import (
	"context"

	"github.com/gofiber/fiber/v3/log"
	"github.com/roledio/roled/auth/internal/errors"
	"github.com/roledio/roled/auth/internal/models"
	"github.com/roledio/roled/auth/internal/utils/contextutil"
	pkgerrors "github.com/roledio/roled/auth/pkg/errors"
)

func (s *service) GetUsers(ctx context.Context, req *models.GetUsersRequest) ([]models.UserDetails, int, error) {
	account := contextutil.GetAccount(ctx)
	if account == nil {
		return nil, 0, errors.ErrCtxAccountNotFound
	}
	users, total, err := s.registry.UserRepository().FindAccountUsers(ctx, account.ID, req)
	if err != nil {
		log.WithContext(ctx).Errorw("Failed to find account users", "error", err, "account_id", account.ID)
		return nil, 0, pkgerrors.ErrSystemError.WithError(err)
	}
	return users, total, nil
}
