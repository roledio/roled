package user

import (
	"context"

	"github.com/roledio/roled/auth/internal/models"
)

func (s *service) GetUserDetails(ctx context.Context, req *models.GetUserDetailsRequest) (*models.UserDetails, error) {
	// account := contextutil.GetAccount(ctx)
	// if account == nil {
	// 	return nil, pkgerrors.ErrCtxAccountNotFound
	// }
	// user, err := s.accountUsersRepo().FindAccountUser(ctx, account.ID, req.UserID)
	// if err != nil {
	// 	return nil, pkgerrors.ErrSystemError.WithError(err)
	// }
	// if user == nil {
	// 	return nil, domainerrors.ErrUserNotFound
	// }
	// return user, nil
	return nil, nil
}
