package user

import (
	"context"

	"github.com/roledio/roled/auth/internal/models"
)

func (s *service) DeleteUser(ctx context.Context, req *models.GetUserDetailsRequest) error {
	// account := contextutil.GetAccount(ctx)
	// if account == nil {
	// 	return pkgerrors.ErrCtxAccountNotFound
	// }
	// n, err := s.accountUsersRepo().DeleteAccountUser(ctx, account.ID, req.UserID)
	// if err != nil {
	// 	return pkgerrors.ErrSystemError.WithError(err)
	// }
	// if n < 0 {
	// 	return domainerrors.ErrUserHasProjects
	// }
	// if n == 0 {
	// 	return domainerrors.ErrUserNotFound
	// }
	return nil
}
