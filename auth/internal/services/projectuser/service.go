package projectuser

import (
	"context"

	"github.com/roledio/roled/auth/internal/configs"
	"github.com/roledio/roled/auth/internal/constants"
	"github.com/roledio/roled/auth/internal/models"
	"github.com/roledio/roled/auth/internal/queues"
	"github.com/roledio/roled/auth/internal/repositories"
	"github.com/roledio/roled/auth/internal/services/upload"
	pkgredis "github.com/roledio/roled/auth/pkg/redis"
)

type Service interface {
	RenderVerifyEmail(ctx context.Context, req *models.VerifyEmailRequest) (*models.VerifyEmailResult, error)
	RenderForgotPassword(ctx context.Context, req *models.RenderForgotPasswordRequest) (*models.RenderForgotPasswordResult, error)
	SubmitForgotPassword(ctx context.Context, req *models.SubmitForgotPasswordRequest) error
	RenderResetPassword(ctx context.Context, req *models.RenderResetPasswordRequest) (*models.RenderResetPasswordResult, error)
	SubmitResetPassword(ctx context.Context, req *models.SubmitResetPasswordRequest) (*models.SubmitResetPasswordResult, error)
	GetUsers(ctx context.Context, req *models.GetProjectUsersRequest) ([]models.ProjectUserDetails, int, error)
	GetUserDetails(ctx context.Context, req *models.GetProjectUserDetailsRequest) (*models.ProjectUserDetails, error)
	GetCurrentUserDetails(ctx context.Context, includePermissions bool) (*models.ProjectUserDetails, error)
	GetExternalUserDetails(ctx context.Context, req *models.GetExternalUserDetailsRequest) (*models.ProjectUserDetails, error)
	CreateUser(ctx context.Context, req *models.CreateProjectUserRequest) (*models.ProjectUserDetails, error)
	UpdateUser(ctx context.Context, req *models.UpdateProjectUserRequest) (*models.ProjectUserDetails, error)
	UpdateCurrentUser(ctx context.Context, req *models.UpdateCurrentUserRequest) (*models.ProjectUserDetails, error)
	DeleteUser(ctx context.Context, req *models.DeleteProjectUserRequest) error
	ResendVerificationEmail(ctx context.Context, req *models.ResendVerificationEmailRequest) error
	RequestPasswordReset(ctx context.Context, req *models.RequestPasswordResetRequest) error
	InviteUser(ctx context.Context, req *models.InviteUserRequest) (*models.ProjectUserDetails, error)
	RenderActivateProjectUser(ctx context.Context, req *models.RenderActivateProjectUserRequest) (*models.RenderActivateProjectUserResponse, error)
	SubmitActivateProjectUser(ctx context.Context, req *models.SubmitActivateProjectUserRequest) (*models.SubmitActivateProjectUserResponse, error)
}

type service struct {
	defaultConfig  *configs.DefaultConfig
	registry       repositories.Registry
	redisService   pkgredis.Service
	emailPublisher queues.Publisher
	uploadService  upload.Service
	uploadBaseURL  string
}

func NewService(
	defaultConfig *configs.DefaultConfig,
	registry repositories.Registry,
	uploadService upload.Service,
	redisService pkgredis.Service,
	emailPublisher queues.Publisher) Service {

	var uploadBaseURL string
	switch defaultConfig.Upload.Driver {
	case constants.UploadDriverLocal:
		uploadBaseURL = defaultConfig.BaseURL + "/uploads"
	case constants.UploadDriverS3:
		uploadBaseURL = defaultConfig.Upload.S3.BaseURL
	}
	return &service{
		defaultConfig:  defaultConfig,
		registry:       registry,
		redisService:   redisService,
		emailPublisher: emailPublisher,
		uploadService:  uploadService,
		uploadBaseURL:  uploadBaseURL,
	}
}
