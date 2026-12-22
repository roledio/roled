package user

import (
	"context"

	"github.com/roledio/roled/auth/internal/models"
)

func (s *service) UpdateUser(ctx context.Context, req *models.UpdateUserRequest) (*models.UserDetails, error) {
	// account := contextutil.GetAccount(ctx)
	// if account == nil {
	// 	return nil, pkgerrors.ErrCtxAccountNotFound
	// }
	// existing, err := s.accountUsersRepo().FindAccountUser(ctx, account.ID, req.UserID)
	// if err != nil {
	// 	return nil, pkgerrors.ErrSystemError.WithError(err)
	// }
	// if existing == nil {
	// 	return nil, domainerrors.ErrUserNotFound
	// }
	// passwordHash := ""
	// if req.Password != "" {
	// 	passwordHash, err = passwordutil.HashPassword(req.Password)
	// 	if err != nil {
	// 		return nil, pkgerrors.ErrSystemError.WithError(err)
	// 	}
	// } else {
	// 	entity, e := s.registry.UserRepository().FindByID(ctx, req.UserID)
	// 	if e != nil {
	// 		return nil, pkgerrors.ErrSystemError.WithError(e)
	// 	}
	// 	if entity != nil && entity.PasswordHash != nil {
	// 		passwordHash = *entity.PasswordHash
	// 	}
	// }
	// email := strings.ToLower(strings.TrimSpace(req.Email))
	// avatar := strings.TrimSpace(req.AvatarURL)
	// var avatarPtr *string
	// if avatar != "" {
	// 	avatarPtr = &avatar
	// }
	// user := &entities.User{ID: req.UserID, AccountID: account.ID, Email: &email, PasswordHash: &passwordHash, DisplayName: strings.TrimSpace(req.DisplayName), AvatarURL: avatarPtr}
	// projects, err := s.validateAccountUserProjects(ctx, account.ID, req.Projects, *req.IsActive)
	// if err != nil {
	// 	return nil, err
	// }
	// if err = s.registry.Tx(func(reg repositories.Registry) error {
	// 	return s.accountUsersRepoFor(reg).ReplaceAccountUser(ctx, user, projects)
	// }); err != nil {
	// 	if errors.Is(err, sql.ErrNoRows) {
	// 		return nil, domainerrors.ErrUserNotFound
	// 	}
	// 	log.WithContext(ctx).Errorw("Failed to update account user", "error", err)
	// 	return nil, pkgerrors.ErrSystemError.WithError(err)
	// }
	// return s.accountUsersRepo().FindAccountUser(ctx, account.ID, req.UserID)
	return nil, nil
}
