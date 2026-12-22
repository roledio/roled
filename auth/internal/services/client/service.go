package client

import (
	"context"

	"github.com/roledio/roled/auth/internal/configs"
	"github.com/roledio/roled/auth/internal/models"
	"github.com/roledio/roled/auth/internal/repositories"
	pkgredis "github.com/roledio/roled/auth/pkg/redis"
)

type Service interface {
	GetClients(ctx context.Context, req *models.GetClientsRequest) ([]models.ClientDetails, int, error)
	GetClientDetails(ctx context.Context, req *models.GetClientDetailsRequest) (*models.ClientDetails, error)
	CreateClient(ctx context.Context, req *models.CreateClientRequest) (*models.ClientDetailsAndPermissions, error)
	UpdateClient(ctx context.Context, req *models.UpdateClientRequest) (*models.ClientDetailsAndPermissions, error)
	DeleteClient(ctx context.Context, req *models.DeleteClientRequest) error
}

type service struct {
	defaultConfig *configs.DefaultConfig
	registry      repositories.Registry
	redisService  pkgredis.Service
}

func NewService(defaultConfig *configs.DefaultConfig, registry repositories.Registry, redisService pkgredis.Service) Service {
	return &service{
		defaultConfig: defaultConfig,
		registry:      registry,
		redisService:  redisService,
	}
}
