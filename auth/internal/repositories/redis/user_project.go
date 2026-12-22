package redis

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v3/log"
	"github.com/roledio/roled/auth/internal/constants/rediskeys"
	"github.com/roledio/roled/auth/internal/entities"
	"github.com/roledio/roled/auth/internal/models"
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

// Count implements [interfaces.UserProjectRepository].
func (r *userProjectRepository) Count(ctx context.Context, req *models.GetProjectUsersRequest) (int, error) {
	// Don't cache count queries
	return r.repo.Count(ctx, req)
}

// FindAll implements [interfaces.UserProjectRepository].
func (r *userProjectRepository) FindAll(ctx context.Context, req *models.GetProjectUsersRequest) ([]interfaces.UserAndRole, error) {
	// Don't cache paginated lists
	return r.repo.FindAll(ctx, req)
}

// FindByProjectIDAndExternalUserID implements [interfaces.UserProjectRepository].
func (r *userProjectRepository) FindByProjectIDAndExternalUserID(ctx context.Context, projectID, externalUserID string) (*entities.User, error) {
	cacheKey := rediskeys.UserByProjectIDAndExternalUserID(projectID, externalUserID)
	var user entities.User

	found, err := r.redis.GetData(ctx, cacheKey, &user)
	if err != nil {
		log.WithContext(ctx).Warnw("Failed to get user from redis cache, falling back to DB", "error", err, "project_id", projectID, "external_user_id", externalUserID)
	} else if found {
		return &user, nil
	}

	userPtr, err := r.repo.FindByProjectIDAndExternalUserID(ctx, projectID, externalUserID)
	if err != nil {
		return nil, err
	}
	if userPtr == nil {
		return nil, nil
	}

	if setErr := r.redis.SetData(ctx, cacheKey, userPtr, r.ttl); setErr != nil {
		log.WithContext(ctx).Warnw("Failed to cache user in redis", "error", setErr, "project_id", projectID, "external_user_id", externalUserID)
	}

	return userPtr, nil
}

// FindByProjectIDAndExternalUserIDJoinRole implements [interfaces.UserProjectRepository].
func (r *userProjectRepository) FindByProjectIDAndExternalUserIDJoinRole(ctx context.Context, projectID, externalUserID string) (*interfaces.UserAndRole, error) {
	// Don't cache join queries
	return r.repo.FindByProjectIDAndExternalUserIDJoinRole(ctx, projectID, externalUserID)
}

// FindByIDAndProjectID implements [interfaces.UserProjectRepository].
func (r *userProjectRepository) FindByIDAndProjectID(ctx context.Context, id string, projectID string) (*entities.User, error) {
	return r.repo.FindByIDAndProjectID(ctx, id, projectID)
}

// FindByIDAndProjectIDJoinRole implements [interfaces.UserProjectRepository].
func (r *userProjectRepository) FindByIDAndProjectIDJoinRole(ctx context.Context, userID, projectID string) (*interfaces.UserAndRole, error) {
	// Don't cache join queries
	return r.repo.FindByIDAndProjectIDJoinRole(ctx, userID, projectID)
}

// DeleteByProjectID implements [interfaces.UserProjectRepository].
func (r *userProjectRepository) DeleteByProjectID(ctx context.Context, projectID string) (int, error) {
	// Don't cache delete operations
	return r.repo.DeleteByProjectID(ctx, projectID)
}
