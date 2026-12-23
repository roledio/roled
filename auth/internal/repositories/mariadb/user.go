package mariadb

import (
	"context"
	"database/sql"
	"errors"
	"strings"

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

func (r *userRepository) FindByAccountIDAndEmail(ctx context.Context, accountID, email string) (*entities.User, error) {
	var q = `SELECT * FROM users WHERE account_id = ? AND email = ? AND deleted_at IS NULL LIMIT 1`
	var user entities.User
	err := r.qx.GetContext(ctx, &user, q, accountID, email)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &user, err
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

func (r *userRepository) FindAccountUsers(ctx context.Context, accountID string, req *models.GetUsersRequest) ([]models.UserDetails, int, error) {
	where := `u.account_id = ? AND u.deleted_at IS NULL`
	args := []any{accountID}
	if req.ProjectID != "" {
		where += ` AND EXISTS (SELECT 1 FROM user_projects px WHERE px.user_id = u.id AND px.project_id = ?)`
		args = append(args, req.ProjectID)
	}
	if s := strings.TrimSpace(req.Search); s != "" {
		where += ` AND (u.display_name LIKE ? OR u.email LIKE ?)`
		like := repositories.WithPercentAround(s)
		args = append(args, like, like)
	}
	if req.IsActive != nil {
		// is_active is derived from MAX(user_projects.is_active); a user with no
		// project memberships is inactive.
		if *req.IsActive {
			where += ` AND EXISTS (SELECT 1 FROM user_projects pa WHERE pa.user_id = u.id AND pa.is_active = 1)`
		} else {
			where += ` AND NOT EXISTS (SELECT 1 FROM user_projects pa WHERE pa.user_id = u.id AND pa.is_active = 1)`
		}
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
	columns := map[string]string{
		"name":         "u.display_name",
		"display_name": "u.display_name",
		"email":        "u.email",
		"is_active":    "is_active",
		"is_verified":  "is_email_verified",
		"created_at":   "u.created_at",
		"updated_at":   "u.updated_at",
	}
	column, ok := columns[strings.TrimSpace(req.SortBy)]
	sortDir := repositories.FixSortDir(req.SortDir)
	if !ok {
		column = "u.display_name"
		sortDir = "ASC"
	}
	queryArgs := append(append([]any{}, args...), req.Limit(), req.Offset())
	var users []models.ProjectUserDetails
	q := `SELECT u.id,u.created_at,u.updated_at,u.email,u.display_name,u.avatar_url,u.email_verified_at IS NOT NULL AS is_email_verified, COALESCE(MAX(up.is_active),0) AS is_active FROM users u LEFT JOIN user_projects up ON up.user_id = u.id WHERE ` + where + ` GROUP BY u.id ORDER BY ` + column + ` ` + sortDir + ` LIMIT ? OFFSET ?`
	if err := r.qx.SelectContext(ctx, &users, q, queryArgs...); err != nil {
		return nil, 0, err
	}
	projectsByUser, err := r.findAccountUserProjectsByUserIDs(ctx, accountID, userIDsOf(users))
	if err != nil {
		return nil, 0, err
	}
	result := make([]models.UserDetails, 0, len(users))
	for _, user := range users {
		projects := projectsByUser[user.ID]
		if projects == nil {
			projects = []models.AccountUserProject{}
		}
		result = append(result, models.UserDetails{
			ProjectUserDetails: user,
			Projects:           projects,
		})
	}
	return result, total, nil
}

func userIDsOf(users []models.ProjectUserDetails) []string {
	ids := make([]string, 0, len(users))
	for _, u := range users {
		ids = append(ids, u.ID)
	}
	return ids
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
	if projects == nil {
		projects = []models.AccountUserProject{}
	}
	return &models.UserDetails{ProjectUserDetails: user, Projects: projects}, nil
}

func (r *userRepository) findAccountUserProjects(ctx context.Context, userID, accountID string) ([]models.AccountUserProject, error) {
	byUser, err := r.findAccountUserProjectsByUserIDs(ctx, accountID, []string{userID})
	if err != nil {
		return nil, err
	}
	return byUser[userID], nil
}

func (r *userRepository) findAccountUserProjectsByUserIDs(ctx context.Context, accountID string, userIDs []string) (map[string][]models.AccountUserProject, error) {
	result := make(map[string][]models.AccountUserProject, len(userIDs))
	if len(userIDs) == 0 {
		return result, nil
	}
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(userIDs)), ",")
	args := make([]any, 0, len(userIDs)+1)
	args = append(args, accountID)
	for _, id := range userIDs {
		args = append(args, id)
	}
	q := `SELECT up.user_id,up.project_id,p.name AS project_name,p.logo_url AS project_logo_url,COALESCE(r.id,'') AS role_id,COALESCE(r.name,'') AS role_name,up.external_user_id,up.is_active FROM user_projects up JOIN projects p ON p.id=up.project_id AND p.account_id=? AND p.deleted_at IS NULL LEFT JOIN user_roles ur ON ur.user_project_id=up.id LEFT JOIN roles r ON r.id=ur.role_id WHERE up.user_id IN (` + placeholders + `) ORDER BY p.name`
	var rows []models.AccountUserProject
	if err := r.qx.SelectContext(ctx, &rows, q, args...); err != nil {
		return nil, err
	}
	for _, row := range rows {
		result[row.UserID] = append(result[row.UserID], row)
	}
	return result, nil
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
