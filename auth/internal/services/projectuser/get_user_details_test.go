package projectuser

import (
	"context"
	"testing"
	"time"

	"github.com/roledio/roled/auth/internal/constants"
	"github.com/roledio/roled/auth/internal/entities"
	"github.com/roledio/roled/auth/internal/errors"
	"github.com/roledio/roled/auth/internal/models"
	"github.com/roledio/roled/auth/internal/repositories/interfaces"
	interfacemocks "github.com/roledio/roled/auth/internal/repositories/interfaces/mocks"
	repositorymocks "github.com/roledio/roled/auth/internal/repositories/mocks"
	"github.com/stretchr/testify/assert"
	"go.openly.dev/pointy"
)

func TestUserService_GetUserDetails_Success(t *testing.T) {
	ctx := context.Background()
	account := &entities.Account{ID: "account-1", IsSystem: false}
	ctx = context.WithValue(ctx, constants.CtxAccount, account)

	mockRegistry := repositorymocks.NewMockRegistry(t)
	mockProjectRepo := interfacemocks.NewMockProjectRepository(t)
	mockUserProjectRepo := interfacemocks.NewMockUserProjectRepository(t)

	req := &models.GetProjectUserDetailsRequest{ProjectID: "project-1", UserID: "user-1"}
	mockRegistry.EXPECT().ProjectRepository().Return(mockProjectRepo)
	mockRegistry.EXPECT().UserProjectRepository().Return(mockUserProjectRepo)

	project := &entities.Project{ID: "project-1", AccountID: account.ID, IsSystem: false}
	mockProjectRepo.EXPECT().FindByIDAndAccountID(ctx, "project-1", account.ID).Return(project, nil)

	now := time.Now().UTC()
	userRow := &interfaces.UserAndRole{
		User: entities.User{
			ID:              "user-1",
			CreatedAt:       now,
			UpdatedAt:       now,
			Email:           pointy.String("detail@example.com"),
			DisplayName:     "Detail User",
			AvatarURL:       pointy.String("http://example.com/avatar.png"),
			IsActive:        false,
			EmailVerifiedAt: nil,
		},
		RoleID:   "role-2",
		RoleName: "Member",
	}
	mockUserProjectRepo.EXPECT().FindByIDAndProjectIDJoinRole(ctx, "user-1", "project-1").Return(userRow, nil)

	service := NewService(newDefaultConfig(), mockRegistry, nil, nil, nil)
	userDetails, err := service.GetUserDetails(ctx, req)

	assert.NoError(t, err)
	assert.NotNil(t, userDetails)
	assert.Equal(t, "user-1", userDetails.ID)
	assert.Equal(t, "detail@example.com", *userDetails.Email)
	assert.Equal(t, "Detail User", userDetails.DisplayName)
	assert.Equal(t, "http://example.com/avatar.png", *userDetails.AvatarURL)
	assert.False(t, userDetails.IsActive)
	assert.False(t, userDetails.IsEmailVerified)
	assert.Equal(t, "role-2", userDetails.RoleID)
	assert.Equal(t, "Member", userDetails.RoleName)
}

func TestUserService_GetUserDetails_NotFound(t *testing.T) {
	ctx := context.Background()
	account := &entities.Account{ID: "account-1", IsSystem: false}
	ctx = context.WithValue(ctx, constants.CtxAccount, account)

	mockRegistry := repositorymocks.NewMockRegistry(t)
	mockProjectRepo := interfacemocks.NewMockProjectRepository(t)
	mockUserProjectRepo := interfacemocks.NewMockUserProjectRepository(t)

	req := &models.GetProjectUserDetailsRequest{ProjectID: "project-1", UserID: "user-1"}
	mockRegistry.EXPECT().ProjectRepository().Return(mockProjectRepo)
	mockRegistry.EXPECT().UserProjectRepository().Return(mockUserProjectRepo)

	project := &entities.Project{ID: "project-1", AccountID: account.ID, IsSystem: false}
	mockProjectRepo.EXPECT().FindByIDAndAccountID(ctx, "project-1", account.ID).Return(project, nil)
	mockUserProjectRepo.EXPECT().FindByIDAndProjectIDJoinRole(ctx, "user-1", "project-1").Return(nil, nil)

	service := NewService(newDefaultConfig(), mockRegistry, nil, nil, nil)
	userDetails, err := service.GetUserDetails(ctx, req)

	assert.Nil(t, userDetails)
	assert.Equal(t, errors.ErrUserNotFound, err)
}
