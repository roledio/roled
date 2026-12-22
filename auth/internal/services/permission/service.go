package permission

import (
	"context"

	"github.com/roledio/roled/auth/internal/configs"
	"github.com/roledio/roled/auth/internal/models"
	"github.com/roledio/roled/auth/internal/repositories"
)

type Service interface {
	GetPermissions(ctx context.Context, req *models.GetPermissionsRequest) ([]models.PermissionDetails, int, error)
}

type service struct {
	defaultConfig *configs.DefaultConfig
	registry      repositories.Registry
}

func NewService(defaultConfig *configs.DefaultConfig, registry repositories.Registry) Service {
	return &service{
		defaultConfig: defaultConfig,
		registry:      registry,
	}
}
