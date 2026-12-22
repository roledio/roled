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

type userRepository struct {
	qx repositories.QueryExecutor
}

func NewUserRepository(qx repositories.QueryExecutor) interfaces.UserRepository {
	return &userRepository{qx: qx}
}

func (r *userRepository) Count(ctx context.Context, req *models.GetProjectUsersRequest) (int, error) {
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

func (r *userRepository) FindAll(ctx context.Context, req *models.GetProjectUsersRequest) ([]interfaces.UserAndRole, error) {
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

func (r *userRepository) buildUserQuery(sb sq.SelectBuilder, req *models.GetProjectUsersRequest) sq.SelectBuilder {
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

func (r *userRepository) FindByAccountIDAndEmail(ctx context.Context, accountID, email string) (*entities.User, error) {
	var q = `SELECT * FROM users WHERE account_id = ? AND email = ? AND deleted_at IS NULL LIMIT 1`
	var user entities.User
	err := r.qx.GetContext(ctx, &user, q, accountID, email)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &user, err
}

func (r *userRepository) FindByProjectIDAndExternalUserID(ctx context.Context, projectID, externalUserID string) (*entities.User, error) {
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

func (r *userRepository) FindByProjectIDAndExternalUserIDJoinRole(ctx context.Context, projectID, externalUserID string) (*interfaces.UserAndRole, error) {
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

func (r *userRepository) Create(ctx context.Context, user *entities.User) error {
	var q = `INSERT INTO users (
				id,
				account_id,
				email,
				email_verified_at,
				password_hash,
				display_name,
				avatar_url,
				is_active
			) VALUES (
				:id,
				:account_id,
				:email,
				:email_verified_at,
				:password_hash,
				:display_name,
				:avatar_url,
				:is_active
			)`
	_, err := r.qx.NamedExecContext(ctx, q, user)
	return err
}

func (r *userRepository) FindByID(ctx context.Context, id string) (*entities.User, error) {
	var q = `SELECT * FROM users WHERE id = ? AND deleted_at IS NULL LIMIT 1`
	var user entities.User
	err := r.qx.GetContext(ctx, &user, q, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &user, err
}

// FindByIDAndAccountID implements [interfaces.UserRepository].
func (r *userRepository) FindByIDAndAccountID(ctx context.Context, id string, accountID string) (*entities.User, error) {
	var q = `SELECT * FROM users WHERE id = ? AND account_id = ? AND deleted_at IS NULL LIMIT 1`
	var user entities.User
	err := r.qx.GetContext(ctx, &user, q, id, accountID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &user, err
}

func (r *userRepository) FindByIDAndProjectID(ctx context.Context, id string, projectID string) (*entities.User, error) {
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

func (r *userRepository) FindByIDAndProjectIDJoinRole(ctx context.Context, userID, projectID string) (*interfaces.UserAndRole, error) {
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

func (r *userRepository) SetEmailVerified(ctx context.Context, userID string) (int, error) {
	var q = `UPDATE users SET 
				email_verified_at = NOW(4), 
				updated_at = NOW(4) 
			WHERE id = ? 
			AND deleted_at IS NULL 
			AND email_verified_at IS NULL`
	return repositories.ExecOne(ctx, r.qx, q, userID)
}

func (r *userRepository) UpdatePassword(ctx context.Context, userID, passwordHash string) (int, error) {
	var q = "UPDATE users SET password_hash = ?, updated_at = NOW(4) WHERE id = ? AND deleted_at IS NULL"
	return repositories.ExecOne(ctx, r.qx, q, passwordHash, userID)
}

func (r *userRepository) Update(ctx context.Context, user *entities.User) (int, error) {
	var q = `UPDATE users SET
				account_id = :account_id,
				email = :email,
				email_verified_at = :email_verified_at,
				password_hash = :password_hash,
				display_name = :display_name,
				is_active = :is_active,
				avatar_url = :avatar_url,
				updated_at = NOW(4)
			WHERE id = :id AND deleted_at IS NULL`
	n, err := repositories.NamedExecOne(ctx, r.qx, q, user)
	return n, err
}

func (r *userRepository) DeleteByID(ctx context.Context, userID string) (int, error) {
	var q = `UPDATE users SET
				deleted_at = NOW(4),
				updated_at = NOW(4)
			WHERE id = ? AND deleted_at IS NULL`
	return repositories.ExecOne(ctx, r.qx, q, userID)
}

func (r *userRepository) DeleteByAccountID(ctx context.Context, accountID string) (int, error) {
	var q = `UPDATE users SET
				deleted_at = NOW(4),
				updated_at = NOW(4)
			WHERE account_id = ? AND deleted_at IS NULL`
	return repositories.Exec(ctx, r.qx, q, accountID)
}

func (r *userRepository) DeleteByProjectID(ctx context.Context, projectID string) (int, error) {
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

func (r *userRepository) FindAccountUsers(ctx context.Context, accountID string, req *models.GetUsersRequest) ([]models.UserDetails, int, error) {
	where := `u.account_id = ? AND u.deleted_at IS NULL`
	args := []any{accountID}
	if req.ProjectID != "" {
		where += ` AND EXISTS (SELECT 1 FROM user_projects px WHERE px.user_id=u.id AND px.project_id=?)`
		args = append(args, req.ProjectID)
	}
	if s := strings.TrimSpace(req.Search); s != "" {
		where += ` AND (u.display_name LIKE ? OR u.email LIKE ?)`
		like := repositories.WithPercentAround(s)
		args = append(args, like, like)
	}
	if req.IsActive != nil {
		where += ` AND EXISTS (SELECT 1 FROM user_projects pa WHERE pa.user_id=u.id AND pa.is_active=?)`
		args = append(args, *req.IsActive)
	}
	if req.IsVerified != nil {
		if *req.IsVerified {
			where += ` AND u.email_verified_at IS NOT NULL`
		} else {
			where += ` AND u.email_verified_at IS NULL`
		}
	}
	var total int
	if err := r.qx.GetContext(ctx, &total, `SELECT COUNT(*) FROM users u WHERE `+where, args...); err != nil {
		return nil, 0, err
	}
	req.SetDefaults()
	columns := map[string]string{"name": "u.display_name", "display_name": "u.display_name", "updated_at": "u.updated_at"}
	column, ok := columns[req.SortBy]
	if !ok {
		column = "u.display_name"
	}
	direction := strings.ToUpper(req.SortDir)
	if direction != "DESC" {
		direction = "ASC"
	}
	queryArgs := append(append([]any{}, args...), req.Limit(), req.Offset())
	var users []models.ProjectUserDetails
	q := `SELECT u.id,u.created_at,u.updated_at,u.email,u.display_name,u.avatar_url,u.email_verified_at IS NOT NULL AS is_email_verified, COALESCE(MAX(up.is_active),0) AS is_active FROM users u LEFT JOIN user_projects up ON up.user_id=u.id WHERE ` + where + ` GROUP BY u.id ORDER BY ` + column + ` ` + direction + ` LIMIT ? OFFSET ?`
	if err := r.qx.SelectContext(ctx, &users, q, queryArgs...); err != nil {
		return nil, 0, err
	}
	result := make([]models.UserDetails, 0, len(users))
	for _, user := range users {
		detail := models.UserDetails{ProjectUserDetails: user}
		projects, err := r.findAccountUserProjects(ctx, user.ID, accountID)
		if err != nil {
			return nil, 0, err
		}
		detail.Projects = projects
		result = append(result, detail)
	}
	return result, total, nil
}

func (r *userRepository) FindAccountUser(ctx context.Context, accountID, userID string) (*models.UserDetails, error) {
	var user models.ProjectUserDetails
	q := `SELECT u.id,u.created_at,u.updated_at,u.email,u.display_name,u.avatar_url,u.email_verified_at IS NOT NULL AS is_email_verified, COALESCE(MAX(up.is_active),0) AS is_active FROM users u LEFT JOIN user_projects up ON up.user_id=u.id WHERE u.id=? AND u.account_id=? AND u.deleted_at IS NULL GROUP BY u.id`
	if err := r.qx.GetContext(ctx, &user, q, userID, accountID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	projects, err := r.findAccountUserProjects(ctx, userID, accountID)
	if err != nil {
		return nil, err
	}
	return &models.UserDetails{ProjectUserDetails: user, Projects: projects}, nil
}

func (r *userRepository) findAccountUserProjects(ctx context.Context, userID, accountID string) ([]models.AccountUserProject, error) {
	var result []models.AccountUserProject
	q := `SELECT up.project_id,p.name AS project_name,COALESCE(r.id,'') AS role_id,COALESCE(r.name,'') AS role_name,up.external_user_id,up.is_active FROM user_projects up JOIN projects p ON p.id=up.project_id AND p.account_id=? LEFT JOIN user_roles ur ON ur.user_project_id=up.id LEFT JOIN roles r ON r.id=ur.role_id WHERE up.user_id=? ORDER BY p.name`
	err := r.qx.SelectContext(ctx, &result, q, accountID, userID)
	return result, err
}

func (r *userRepository) CreateAccountUser(ctx context.Context, user *entities.User, projects []entities.UserProject) error {
	q := `INSERT INTO users(id,account_id,email,password_hash,display_name,avatar_url) VALUES(:id,:account_id,:email,:password_hash,:display_name,:avatar_url)`
	if _, err := r.qx.NamedExecContext(ctx, q, user); err != nil {
		return err
	}
	return r.replaceAccountUserProjects(ctx, user.ID, projects)
}

func (r *userRepository) ReplaceAccountUser(ctx context.Context, user *entities.User, projects []entities.UserProject) error {
	q := `UPDATE users SET email=:email,password_hash=:password_hash,display_name=:display_name,avatar_url=:avatar_url,updated_at=NOW(4) WHERE id=:id AND account_id=:account_id AND deleted_at IS NULL`
	res, err := r.qx.NamedExecContext(ctx, q, user)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return sql.ErrNoRows
	}
	if _, err = r.qx.ExecContext(ctx, `DELETE ur FROM user_roles ur JOIN user_projects up ON up.id=ur.user_project_id WHERE up.user_id=?`, user.ID); err != nil {
		return err
	}
	if _, err = r.qx.ExecContext(ctx, `DELETE FROM user_projects WHERE user_id=?`, user.ID); err != nil {
		return err
	}
	return r.replaceAccountUserProjects(ctx, user.ID, projects)
}

func (r *userRepository) replaceAccountUserProjects(ctx context.Context, userID string, projects []entities.UserProject) error {
	for _, p := range projects {
		if _, err := r.qx.ExecContext(ctx, `INSERT INTO user_projects(id,user_id,project_id,external_user_id,is_active) VALUES(?,?,?,?,?)`, p.ID, userID, p.ProjectID, p.ExternalUserID, p.IsActive); err != nil {
			return err
		}
		// if p.RoleID != "" {
		// 	if _, err := r.qx.ExecContext(ctx, `INSERT INTO user_roles(user_project_id,role_id) VALUES(?,?)`, p.ID, p.RoleID); err != nil {
		// 		return err
		// 	}
		// }
	}
	return nil
}

func (r *userRepository) DeleteAccountUser(ctx context.Context, accountID, userID string) (int, error) {
	var count int
	if err := r.qx.GetContext(ctx, &count, `SELECT COUNT(*) FROM user_projects WHERE user_id=?`, userID); err != nil {
		return 0, err
	}
	if count > 0 {
		return -1, nil
	}
	return repositories.ExecOne(ctx, r.qx, `UPDATE users SET deleted_at=NOW(4),updated_at=NOW(4) WHERE id=? AND account_id=? AND deleted_at IS NULL`, userID, accountID)
}
