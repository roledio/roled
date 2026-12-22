package account

import (
	"context"

	"github.com/roledio/roled/auth/internal/models"
	"github.com/roledio/roled/auth/internal/repositories"
	pkgredis "github.com/roledio/roled/auth/pkg/redis"
)

type Service interface {
	GetAccountDetails(ctx context.Context, req *models.GetAccountDetailsRequest) (*models.GetAccountDetailsResponse, error)
	GetAccounts(ctx context.Context, req *models.GetAccountsRequest) ([]models.GetAccountsResponse, int, error)
	UpdateAccount(ctx context.Context, req *models.UpdateAccountRequest) (*models.UpdateAccountResponse, error)
	DeleteAccount(ctx context.Context, req *models.DeleteAccountRequest) error
}

type service struct {
	registry repositories.Registry
	redis    pkgredis.Service
}

func NewService(registry repositories.Registry, redis pkgredis.Service) Service {
	return &service{
		registry: registry,
		redis:    redis,
	}
}
