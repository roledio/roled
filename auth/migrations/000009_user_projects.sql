-- +goose Up
-- A user is an account-level identity. Project-specific state belongs to the
-- user/project association.
CREATE TABLE user_projects (
    id CHAR(22) NOT NULL,
    created_at TIMESTAMP(4) NOT NULL DEFAULT CURRENT_TIMESTAMP(4),
    user_id CHAR(22) NOT NULL,
    project_id CHAR(22) NOT NULL,
    external_user_id VARCHAR(128),
    is_active BOOLEAN NOT NULL DEFAULT FALSE,
    PRIMARY KEY (id),
    KEY idx_user_projects_project_id_user_id (project_id, user_id),
    CONSTRAINT fk_user_projects_user_id FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    CONSTRAINT fk_user_projects_project_id FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Migrate existing user data to user_projects
INSERT INTO user_projects (id, created_at, user_id, project_id, external_user_id, is_active)
SELECT LEFT(REPLACE(UUID(), '-', ''), 22), created_at, id, project_id, external_user_id, is_active
FROM users where deleted_at IS NULL;

ALTER TABLE user_roles DROP FOREIGN KEY fk_user_roles_user_id;
ALTER TABLE user_roles DROP PRIMARY KEY;
ALTER TABLE user_roles DROP INDEX idx_user_roles_user_id;
ALTER TABLE user_roles ADD COLUMN user_project_id CHAR(22) NULL AFTER created_at;
UPDATE user_roles ur
JOIN user_projects up ON up.user_id = ur.user_id
SET ur.user_project_id = up.id;
ALTER TABLE user_roles DROP COLUMN user_id;
DELETE FROM user_roles WHERE user_project_id IS NULL; -- User without role should not exist on this table
ALTER TABLE user_roles MODIFY user_project_id CHAR(22) NOT NULL;
ALTER TABLE user_roles ADD PRIMARY KEY (user_project_id, role_id);
ALTER TABLE user_roles ADD KEY idx_user_roles_user_project_id (user_project_id);
ALTER TABLE user_roles ADD CONSTRAINT fk_user_roles_user_project_id
    FOREIGN KEY (user_project_id) REFERENCES user_projects(id) ON DELETE CASCADE;

ALTER TABLE users DROP FOREIGN KEY fk_users_project_id;
ALTER TABLE users DROP INDEX idx_users_project_id_deleted_at_created_at;
ALTER TABLE users DROP INDEX idx_users_project_id_email_deleted_at;
ALTER TABLE users DROP INDEX idx_users_project_id_external_user_id_deleted_at;
ALTER TABLE users DROP COLUMN project_id;
ALTER TABLE users DROP COLUMN external_user_id;
ALTER TABLE users ADD KEY idx_users_account_id_deleted_at_created_at (account_id, deleted_at, created_at);

-- User identities are unique per user, not per project
ALTER TABLE user_identities DROP INDEX idx_project_id_user_id_deleted_at;
ALTER TABLE user_identities DROP INDEX uk_provider_provider_user_id_project_id;
CREATE UNIQUE INDEX uk_user_identities_provider_provider_user_id 
ON user_identities(provider, provider_user_id);
CREATE INDEX idx_user_identities_user_id_deleted_at 
ON user_identities(user_id, deleted_at);
ALTER TABLE user_identities DROP COLUMN project_id;

-- +goose Down
ALTER TABLE user_identities ADD COLUMN project_id CHAR(22) NULL AFTER user_id;
UPDATE user_identities ui
JOIN user_projects up ON up.user_id = ui.user_id
SET ui.project_id = up.project_id;
ALTER TABLE user_identities MODIFY project_id CHAR(22) NOT NULL;
ALTER TABLE user_identities ADD KEY idx_project_id_user_id_deleted_at (project_id, user_id, deleted_at);
ALTER TABLE user_identities ADD UNIQUE KEY uk_provider_provider_user_id_project_id (provider, provider_user_id, project_id);
ALTER TABLE user_identities DROP INDEX uk_user_identities_provider_provider_user_id;
ALTER TABLE user_identities DROP INDEX idx_user_identities_user_id_deleted_at;

ALTER TABLE users DROP INDEX idx_users_account_id_deleted_at_created_at;
ALTER TABLE users ADD COLUMN project_id CHAR(22) NULL AFTER account_id;
ALTER TABLE users ADD COLUMN external_user_id VARCHAR(128) NULL;
UPDATE users u JOIN user_projects up ON up.user_id = u.id
SET u.project_id = up.project_id, u.external_user_id = up.external_user_id;
ALTER TABLE users MODIFY project_id CHAR(22) NOT NULL;
ALTER TABLE users ADD KEY idx_users_project_id_deleted_at_created_at (project_id, deleted_at, created_at);
ALTER TABLE users ADD KEY idx_users_project_id_email_deleted_at (project_id, email, deleted_at);
ALTER TABLE users ADD KEY idx_users_project_id_external_user_id_deleted_at (project_id, external_user_id, deleted_at);
ALTER TABLE users ADD CONSTRAINT fk_users_project_id FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE;

ALTER TABLE user_roles DROP FOREIGN KEY fk_user_roles_user_project_id;
ALTER TABLE user_roles DROP INDEX idx_user_roles_user_project_id;
ALTER TABLE user_roles DROP PRIMARY KEY;
ALTER TABLE user_roles ADD COLUMN user_id CHAR(22) NULL AFTER created_at;
UPDATE user_roles ur JOIN user_projects up ON up.id = ur.user_project_id
SET ur.user_id = up.user_id;
DELETE FROM user_roles WHERE user_id IS NULL;
ALTER TABLE user_roles DROP COLUMN user_project_id;
ALTER TABLE user_roles MODIFY user_id CHAR(22) NOT NULL;
ALTER TABLE user_roles ADD PRIMARY KEY (user_id, role_id);
ALTER TABLE user_roles ADD KEY idx_user_roles_user_id (user_id);
ALTER TABLE user_roles ADD CONSTRAINT fk_user_roles_user_id FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE;

DROP TABLE user_projects;
