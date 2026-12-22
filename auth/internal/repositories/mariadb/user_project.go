package mariadb

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	sq "github.com/Masterminds/squirrel"
	"github.com/roledio/roled/auth/internal/entities"
	"github.com/roledio/roled/auth/internal/models"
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

func (r *userProjectRepository) Count(ctx context.Context, req *models.GetProjectUsersRequest) (int, error) {
	sb := sq.Select("COUNT(*)").
		From("users u").
		LeftJoin("user_projects up ON up.user_id = u.id AND up.project_id = ?", req.ProjectID).
		LeftJoin("user_roles ur ON ur.user_project_id = up.id").
		LeftJoin("roles r ON ur.role_id = r.id")
	sb = r.buildUserQuery(sb, req)
	// Build and execute query
	q, args, err := sb.ToSql()
	if err != nil {
		return 0, err
	}
	var count int
	err = r.qx.GetContext(ctx, &count, q, args...)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (r *userProjectRepository) FindAll(ctx context.Context, req *models.GetProjectUsersRequest) ([]interfaces.UserAndRole, error) {
	sb := sq.Select(userAndRoleColumns...).
		From("users u").
		Join("user_projects up ON up.user_id = u.id AND up.project_id = ?", req.ProjectID).
		LeftJoin("user_roles ur ON ur.user_project_id = up.id").
		LeftJoin("roles r ON ur.role_id = r.id")
	sb = r.buildUserQuery(sb, req)
	// Apply pagination and sorting
	req.SetDefaults()
	sb = sb.Offset(uint64(req.Offset())).Limit(uint64(req.Limit()))
	sortBy := strings.TrimSpace(req.SortBy)
	sortDir := repositories.FixSortDir(req.SortDir)
	mapSortBy := map[string]string{
		"display_name":     "u.display_name",
		"email":            "u.email",
		"is_active":        "up.is_active",
		"external_user_id": "up.external_user_id",
		"created_at":       "u.created_at",
		"updated_at":       "u.updated_at",
		"role_name":        "r.name",
	}
	if column, ok := mapSortBy[sortBy]; ok {
		sortBy = column
	} else {
		sortBy = "u.created_at" // Default sorting is by created_at descending
		sortDir = "DESC"
	}
	sb = sb.OrderBy(sortBy + " " + sortDir)
	// Build and execute query
	q, args, err := sb.ToSql()
	if err != nil {
		return nil, err
	}
	var users []interfaces.UserAndRole
	err = r.qx.SelectContext(ctx, &users, q, args...)
	if err != nil {
		return nil, err
	}
	return users, nil
}

// userColumns lists the users table columns scanned into [entities.User].
// users.is_active and users.external_user_id are excluded: the latter no
// longer exists on the users table, and in project context the active flag
// comes from the user_projects membership.
const userColumns = `u.id, u.created_at, u.updated_at, u.deleted_at, u.account_id,
	u.email, u.email_verified_at, u.password_hash, u.display_name, u.avatar_url`

// userAndRoleColumns lists the columns scanned into [interfaces.UserAndRole].
// users.is_active is intentionally excluded: in a project context the active
// flag comes from the user_projects membership (up.is_active).
var userAndRoleColumns = []string{
	"u.id", "u.created_at", "u.updated_at", "u.deleted_at", "u.account_id",
	"u.email", "u.email_verified_at", "u.password_hash", "u.display_name", "u.avatar_url",
	"up.project_id", "up.external_user_id", "up.is_active",
	"COALESCE(r.id, '') as role_id", "COALESCE(r.name, '') as role_name",
}

func (r *userProjectRepository) buildUserQuery(sb sq.SelectBuilder, req *models.GetProjectUsersRequest) sq.SelectBuilder {
	sb = sb.Where(sq.Eq{"u.deleted_at": nil, "up.project_id": req.ProjectID})
	search := strings.TrimSpace(req.Search)
	if search != "" {
		like := repositories.WithPercentAround(search)
		sb = sb.Where(sq.Or{
			sq.Like{"u.email": like},
			sq.Like{"u.display_name": like},
			sq.Like{"up.external_user_id": like},
		})
	}
	if req.IsActive != nil {
		sb = sb.Where(sq.Eq{"up.is_active": *req.IsActive})
	}
	if req.RoleID != nil {
		sb = sb.Where(sq.Eq{"r.id": *req.RoleID})
	}
	return sb
}

func (r *userProjectRepository) FindByProjectIDAndExternalUserID(ctx context.Context, projectID, externalUserID string) (*entities.User, error) {
	var q = `SELECT ` + userColumns + `, up.external_user_id, up.is_active
		FROM users u
		JOIN user_projects up ON up.user_id = u.id AND up.project_id = ?
		WHERE up.external_user_id = ?
		AND u.deleted_at IS NULL
		LIMIT 1`
	var user entities.User
	err := r.qx.GetContext(ctx, &user, q, projectID, externalUserID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &user, err
}

func (r *userProjectRepository) FindByProjectIDAndExternalUserIDJoinRole(ctx context.Context, projectID, externalUserID string) (*interfaces.UserAndRole, error) {
	var q = `SELECT ` + strings.Join(userAndRoleColumns, ", ") + `
			FROM users u
			JOIN user_projects up ON up.user_id = u.id AND up.project_id = ?
			LEFT JOIN user_roles ur ON ur.user_project_id = up.id
			LEFT JOIN roles r ON ur.role_id = r.id
			WHERE up.project_id = ? AND up.external_user_id = ? AND u.deleted_at IS NULL LIMIT 1`
	var userRole interfaces.UserAndRole
	err := r.qx.GetContext(ctx, &userRole, q, projectID, projectID, externalUserID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &userRole, err
}

func (r *userProjectRepository) FindByIDAndProjectID(ctx context.Context, id string, projectID string) (*entities.User, error) {
	var q = `SELECT ` + userColumns + `, up.external_user_id, up.is_active
		FROM users u
		JOIN user_projects up ON up.user_id = u.id AND up.project_id = ?
		WHERE u.id = ? AND u.deleted_at IS NULL LIMIT 1`
	var user entities.User
	err := r.qx.GetContext(ctx, &user, q, projectID, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &user, err
}

func (r *userProjectRepository) FindByIDAndProjectIDJoinRole(ctx context.Context, userID, projectID string) (*interfaces.UserAndRole, error) {
	var q = `SELECT ` + strings.Join(userAndRoleColumns, ", ") + `
			FROM users u
			JOIN user_projects up ON up.user_id = u.id AND up.project_id = ?
			LEFT JOIN user_roles ur ON ur.user_project_id = up.id
			LEFT JOIN roles r ON ur.role_id = r.id
			WHERE u.id = ? AND u.deleted_at IS NULL LIMIT 1`
	var userRole interfaces.UserAndRole
	err := r.qx.GetContext(ctx, &userRole, q, projectID, userID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &userRole, err
}

func (r *userProjectRepository) DeleteByProjectID(ctx context.Context, projectID string) (int, error) {
	// Soft-delete users whose only project membership is this project
	if _, err := r.qx.ExecContext(ctx, `UPDATE users u SET
			u.deleted_at = NOW(4),
			u.updated_at = NOW(4)
		WHERE u.deleted_at IS NULL
		AND EXISTS (SELECT 1 FROM user_projects up WHERE up.user_id = u.id AND up.project_id = ?)
		AND NOT EXISTS (SELECT 1 FROM user_projects up2 WHERE up2.user_id = u.id AND up2.project_id <> ?)`, projectID, projectID); err != nil {
		return 0, err
	}
	// Remove memberships (user_roles are removed via ON DELETE CASCADE)
	return repositories.Exec(ctx, r.qx, `DELETE FROM user_projects WHERE project_id = ?`, projectID)
}
