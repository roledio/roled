package mariadb

import (
	"context"
	"database/sql"
	"errors"

	"github.com/roledio/roled/auth/internal/entities"
	"github.com/roledio/roled/auth/internal/repositories/interfaces"
	"github.com/roledio/roled/auth/pkg/repositories"
)

type userProjectRepository struct {
	qx repositories.QueryExecutor
}

func NewUserProjectRepository(qx repositories.QueryExecutor) interfaces.UserProjectRepository {
	return &userProjectRepository{qx: qx}
}

func (r *userProjectRepository) Create(ctx context.Context, userProject *entities.UserProject) error {
	var q = `INSERT INTO user_projects (
			id,
			user_id,
			project_id,
			external_user_id,
			is_active
		) VALUES (
			:id,
			:user_id,
			:project_id,
			:external_user_id,
			:is_active)`
	_, err := r.qx.NamedExecContext(ctx, q, userProject)
	return err
}

func (r *userProjectRepository) FindByProjectIDAndUserID(ctx context.Context, projectID, userID string) (*entities.UserProject, error) {
	var userProject entities.UserProject
	err := r.qx.GetContext(ctx, &userProject, `SELECT * FROM user_projects WHERE project_id = ? AND user_id = ? LIMIT 1`, projectID, userID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &userProject, err
}

func (r *userProjectRepository) Update(ctx context.Context, userProject *entities.UserProject) (int, error) {
	var q = `UPDATE user_projects SET
			external_user_id = :external_user_id,
			is_active = :is_active
		WHERE id = :id`
	return repositories.NamedExecOne(ctx, r.qx, q, userProject)
}

func (r *userProjectRepository) DeleteByProjectIDAndUserID(ctx context.Context, projectID, userID string) (int, error) {
	return repositories.Exec(ctx, r.qx, `DELETE FROM user_projects WHERE project_id = ? AND user_id = ?`, projectID, userID)
}

func (r *userProjectRepository) CountByUserID(ctx context.Context, userID string) (int, error) {
	var count int
	err := r.qx.GetContext(ctx, &count, `SELECT COUNT(*) FROM user_projects WHERE user_id = ?`, userID)
	return count, err
}
