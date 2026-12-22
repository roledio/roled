package user

import (
	"context"

	"github.com/roledio/roled/auth/internal/models"
)

func (s *service) CreateUser(ctx context.Context, req *models.CreateUserRequest) (*models.UserDetails, error) {
	// account := contextutil.GetAccount(ctx)
	// if account == nil {
	// 	return nil, pkgerrors.ErrCtxAccountNotFound
	// }
	// hash, err := passwordutil.HashPassword(req.Password)
	// if err != nil {
	// 	return nil, pkgerrors.ErrSystemError.WithError(err)
	// }
	// email := strings.ToLower(strings.TrimSpace(req.Email))
	// display := strings.TrimSpace(req.DisplayName)
	// password := hash
	// avatar := strings.TrimSpace(req.AvatarURL)
	// var avatarPtr *string
	// if avatar != "" {
	// 	avatarPtr = &avatar
	// }
	// user := &entities.User{ID: idutil.NewID(), AccountID: account.ID, Email: &email, PasswordHash: &password, DisplayName: display, AvatarURL: avatarPtr}
	// projects, err := s.validateAccountUserProjects(ctx, account.ID, req.Projects, *req.IsActive)
	// if err != nil {
	// 	return nil, err
	// }
	// if err = s.registry.Tx(func(reg repositories.Registry) error {
	// 	return s.accountUsersRepoFor(reg).CreateAccountUser(ctx, user, projects)
	// }); err != nil {
	// 	log.WithContext(ctx).Errorw("Failed to create account user", "error", err)
	// 	return nil, pkgerrors.ErrSystemError.WithError(err)
	// }
	// return s.accountUsersRepo().FindAccountUser(ctx, account.ID, user.ID)
	return nil, nil
}
