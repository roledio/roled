package accesstoken

import (
	"context"

	"github.com/roledio/roled/auth/internal/configs"
	"github.com/roledio/roled/auth/internal/models"
	"github.com/roledio/roled/auth/internal/repositories"
	"github.com/roledio/roled/auth/pkg/redis"
)

const tokenTypeBearer = "bearer"

type Service interface {
	ExchangeToken(ctx context.Context, req *models.ExchangeTokenRequest) (*models.ExchangeTokenResponse, error)
	GetCurrentAccessToken(ctx context.Context) (*models.AccessTokenDetails, error)
	RevokeCurrentToken(ctx context.Context, req *models.RevokeCurrentTokenRequest) error
}

type service struct {
	defaultConfig *configs.DefaultConfig
	registry      repositories.Registry
	redisService  redis.Service
}

func NewService(defaultConfig *configs.DefaultConfig, registry repositories.Registry, redisService redis.Service) Service {
	return &service{
		defaultConfig: defaultConfig,
		registry:      registry,
		redisService:  redisService,
	}
}
