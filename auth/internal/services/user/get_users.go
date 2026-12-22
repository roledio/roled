package user

import (
	"context"

	"github.com/roledio/roled/auth/internal/models"
)

func (s *service) GetUsers(ctx context.Context, req *models.GetUsersRequest) ([]models.UserDetails, int, error) {
	// account := contextutil.GetAccount(ctx)
	// if account == nil {
	// 	return nil, 0, errors.ErrCtxAccountNotFound
	// }
	// users, total, err := s.accountUsersRepo().FindAccountUsers(ctx, account.ID, req)
	// if err != nil {
	// 	log.WithContext(ctx).Errorw("Failed to find account users", "error", err)
	// 	return nil, 0, pkgerrors.ErrSystemError.WithError(err)
	// }
	return nil, 0, nil
}
