package redis

import (
	"context"
	"time"

	"github.com/roledio/roled/auth/internal/entities"
	"github.com/roledio/roled/auth/internal/models"
	"github.com/roledio/roled/auth/internal/repositories/interfaces"
	pkgredis "github.com/roledio/roled/auth/pkg/redis"
)

type userRepository struct {
	repo  interfaces.UserRepository
	redis pkgredis.Service
	ttl   time.Duration
}

// FindByAccountIDAndEmail implements [interfaces.UserRepository].
func (r *userRepository) FindByAccountIDAndEmail(ctx context.Context, accountID string, email string) (*entities.User, error) {
	return r.repo.FindByAccountIDAndEmail(ctx, accountID, email)
}

// FindByID implements [interfaces.UserRepository].
func (r *userRepository) FindByID(ctx context.Context, id string) (*entities.User, error) {
	return r.repo.FindByID(ctx, id)
}

// FindByIDAndAccountID implements [interfaces.UserRepository].
func (r *userRepository) FindByIDAndAccountID(ctx context.Context, id string, accountID string) (*entities.User, error) {
	return r.repo.FindByIDAndAccountID(ctx, id, accountID)
}

func NewUserRepository(repo interfaces.UserRepository, redis pkgredis.Service, ttl time.Duration) interfaces.UserRepository {
	if redis == nil {
		return repo
	}
	return &userRepository{
		repo:  repo,
		redis: redis,
		ttl:   ttl,
	}
}

func (r *userRepository) Create(ctx context.Context, user *entities.User) error {
	// Don't cache newly created data to avoid stale cache if transaction rolls back
	return r.repo.Create(ctx, user)
}

func (r *userRepository) SetEmailVerified(ctx context.Context, userID string) (int, error) {
	return r.repo.SetEmailVerified(ctx, userID)
}

func (r *userRepository) UpdatePassword(ctx context.Context, userID, passwordHash string) (int, error) {
	return r.repo.UpdatePassword(ctx, userID, passwordHash)
}

func (r *userRepository) Update(ctx context.Context, user *entities.User) (int, error) {
	return r.repo.Update(ctx, user)
}

func (r *userRepository) DeleteByID(ctx context.Context, userID string) (int, error) {
	return r.repo.DeleteByID(ctx, userID)
}

func (r *userRepository) DeleteByAccountID(ctx context.Context, accountID string) (int, error) {
	// Don't cache delete operations
	return r.repo.DeleteByAccountID(ctx, accountID)
}

// FindAccountUsers implements [interfaces.UserRepository]. Account user
// listings are not cached; they are always read through to the database.
func (r *userRepository) FindAccountUsers(ctx context.Context, accountID string, req *models.GetUsersRequest) ([]models.UserDetails, int, error) {
	return r.repo.FindAccountUsers(ctx, accountID, req)
}

// FindAccountUser implements [interfaces.UserRepository].
func (r *userRepository) FindAccountUser(ctx context.Context, accountID, userID string) (*models.UserDetails, error) {
	return r.repo.FindAccountUser(ctx, accountID, userID)
}

// CreateAccountUser implements [interfaces.UserRepository]. Don't cache
// newly created data to avoid stale cache if transaction rolls back.
func (r *userRepository) CreateAccountUser(ctx context.Context, user *entities.User, projects []entities.UserProject) error {
	return r.repo.CreateAccountUser(ctx, user, projects)
}

// ReplaceAccountUser implements [interfaces.UserRepository].
func (r *userRepository) ReplaceAccountUser(ctx context.Context, user *entities.User, projects []entities.UserProject) error {
	return r.repo.ReplaceAccountUser(ctx, user, projects)
}

// DeleteAccountUser implements [interfaces.UserRepository].
func (r *userRepository) DeleteAccountUser(ctx context.Context, accountID, userID string) (int, error) {
	return r.repo.DeleteAccountUser(ctx, accountID, userID)
}
