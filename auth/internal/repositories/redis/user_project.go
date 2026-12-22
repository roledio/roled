package redis

import (
	"context"
	"time"

	"github.com/roledio/roled/auth/internal/entities"
	"github.com/roledio/roled/auth/internal/repositories/interfaces"
	pkgredis "github.com/roledio/roled/auth/pkg/redis"
)

type userProjectRepository struct {
	repo  interfaces.UserProjectRepository
	redis pkgredis.Service
	ttl   time.Duration
}

func NewUserProjectRepository(repo interfaces.UserProjectRepository, redis pkgredis.Service, ttl time.Duration) interfaces.UserProjectRepository {
	if redis == nil {
		return repo
	}
	return &userProjectRepository{
		repo:  repo,
		redis: redis,
		ttl:   ttl,
	}
}

func (r *userProjectRepository) Create(ctx context.Context, userProject *entities.UserProject) error {
	// Don't cache newly created data to avoid stale cache if transaction rolls back
	return r.repo.Create(ctx, userProject)
}

func (r *userProjectRepository) FindByProjectIDAndUserID(ctx context.Context, projectID string, userID string) (*entities.UserProject, error) {
	return r.repo.FindByProjectIDAndUserID(ctx, projectID, userID)
}

func (r *userProjectRepository) Update(ctx context.Context, userProject *entities.UserProject) (int, error) {
	return r.repo.Update(ctx, userProject)
}

func (r *userProjectRepository) DeleteByProjectIDAndUserID(ctx context.Context, projectID, userID string) (int, error) {
	return r.repo.DeleteByProjectIDAndUserID(ctx, projectID, userID)
}

func (r *userProjectRepository) CountByUserID(ctx context.Context, userID string) (int, error) {
	return r.repo.CountByUserID(ctx, userID)
}
