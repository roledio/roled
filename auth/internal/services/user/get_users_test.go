package user

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.openly.dev/pointy"

	"github.com/roledio/roled/auth/internal/configs"
	"github.com/roledio/roled/auth/internal/constants"
	"github.com/roledio/roled/auth/internal/entities"
	"github.com/roledio/roled/auth/internal/errors"
	"github.com/roledio/roled/auth/internal/models"
	interfacemocks "github.com/roledio/roled/auth/internal/repositories/interfaces/mocks"
	repositorymocks "github.com/roledio/roled/auth/internal/repositories/mocks"
)

func TestUserService_GetUsers_Success(t *testing.T) {
	ctx := context.Background()
	account := &entities.Account{ID: "account-1", IsSystem: false}
	ctx = context.WithValue(ctx, constants.CtxAccount, account)

	mockRegistry := repositorymocks.NewMockRegistry(t)
	mockUserRepo := interfacemocks.NewMockUserRepository(t)

	req := &models.GetUsersRequest{Search: "jane"}
	mockRegistry.EXPECT().UserRepository().Return(mockUserRepo)

	now := time.Now().UTC()
	users := []models.UserDetails{
		{
			ProjectUserDetails: models.ProjectUserDetails{
				ID:              "user-1",
				CreatedAt:       now,
				UpdatedAt:       now,
				Email:           pointy.String("jane@example.com"),
				DisplayName:     "Jane Doe",
				AvatarURL:       pointy.String("http://example.com/avatar.png"),
				IsActive:        true,
				IsEmailVerified: true,
			},
			Projects: []models.AccountUserProject{
				{ProjectID: "project-1", ProjectName: "Project One", RoleID: "role-1", RoleName: "Admin", IsActive: true},
			},
		},
	}
	mockUserRepo.EXPECT().FindAccountUsers(ctx, account.ID, req).Return(users, 1, nil)

	service := NewService(&configs.DefaultConfig{}, mockRegistry)
	result, total, err := service.GetUsers(ctx, req)

	assert.NoError(t, err)
	assert.Equal(t, 1, total)
	assert.Len(t, result, 1)
	assert.Equal(t, "user-1", result[0].ID)
	assert.Len(t, result[0].Projects, 1)
}

func TestUserService_GetUsers_MissingAccount(t *testing.T) {
	service := NewService(&configs.DefaultConfig{}, repositorymocks.NewMockRegistry(t))

	_, _, err := service.GetUsers(context.Background(), &models.GetUsersRequest{})

	assert.ErrorIs(t, err, errors.ErrCtxAccountNotFound)
}

func TestUserService_GetUsers_RepositoryError(t *testing.T) {
	ctx := context.Background()
	account := &entities.Account{ID: "account-1"}
	ctx = context.WithValue(ctx, constants.CtxAccount, account)

	mockRegistry := repositorymocks.NewMockRegistry(t)
	mockUserRepo := interfacemocks.NewMockUserRepository(t)

	req := &models.GetUsersRequest{}
	mockRegistry.EXPECT().UserRepository().Return(mockUserRepo)
	mockUserRepo.EXPECT().FindAccountUsers(ctx, account.ID, req).Return(nil, 0, assert.AnError)

	service := NewService(&configs.DefaultConfig{}, mockRegistry)
	_, _, err := service.GetUsers(ctx, req)

	assert.Error(t, err)
}

func TestUserService_GetUserDetails_NotFound(t *testing.T) {
	ctx := context.Background()
	account := &entities.Account{ID: "account-1"}
	ctx = context.WithValue(ctx, constants.CtxAccount, account)

	mockRegistry := repositorymocks.NewMockRegistry(t)
	mockUserRepo := interfacemocks.NewMockUserRepository(t)

	req := &models.GetUserDetailsRequest{UserID: "user-404"}
	mockRegistry.EXPECT().UserRepository().Return(mockUserRepo)
	mockUserRepo.EXPECT().FindAccountUser(ctx, account.ID, req.UserID).Return(nil, nil)

	service := NewService(&configs.DefaultConfig{}, mockRegistry)
	_, err := service.GetUserDetails(ctx, req)

	assert.ErrorIs(t, err, errors.ErrUserNotFound)
}

