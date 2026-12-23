package models

import "github.com/roledio/roled/auth/pkg/models"

type GetUsersRequest struct {
	models.PageRequest
	Search     string `query:"search"`
	ProjectID  string `query:"project_id"`
	IsActive   *bool  `query:"is_active"`
	IsVerified *bool  `query:"is_verified"`
}

type AccountUserProject struct {
	UserID         string  `db:"user_id" json:"-"`
	ProjectID      string  `db:"project_id" json:"project_id"`
	ProjectName    string  `db:"project_name" json:"project_name"`
	ProjectLogoURL *string `db:"project_logo_url" json:"project_logo_url"`
	RoleID         string  `db:"role_id" json:"role_id"`
	RoleName       string  `db:"role_name" json:"role_name"`
	ExternalUserID *string `db:"external_user_id" json:"external_user_id"`
	IsActive       bool    `db:"is_active" json:"is_active"`
}

type UserDetails struct {
	ProjectUserDetails
	Projects []AccountUserProject `json:"projects"`
}

type AccountUserProjectInput struct {
	ProjectID      string `json:"project_id" validate:"required"`
	RoleID         string `json:"role_id" validate:"required"`
	ExternalUserID string `json:"external_user_id" validate:"omitempty,max=128"`
}

type CreateUserRequest struct {
	DisplayName string                    `json:"display_name" validate:"required,notblank,max=128"`
	Email       string                    `json:"email" validate:"required,email,max=128"`
	Password    string                    `json:"password" validate:"required,notblank,min=8"`
	AvatarURL   string                    `json:"avatar_url" validate:"omitempty,url,max=512"`
	IsActive    *bool                     `json:"is_active" validate:"required"`
	Projects    []AccountUserProjectInput `json:"projects"`
}

type UpdateUserRequest struct {
	UserID      string                    `uri:"user_id" validate:"required"`
	DisplayName string                    `json:"display_name" validate:"required,notblank,max=128"`
	Email       string                    `json:"email" validate:"required,email,max=128"`
	Password    string                    `json:"password" validate:"omitempty,min=8"`
	AvatarURL   string                    `json:"avatar_url" validate:"omitempty,url,max=512"`
	IsActive    *bool                     `json:"is_active" validate:"required"`
	Projects    []AccountUserProjectInput `json:"projects"`
}

type GetUserDetailsRequest struct {
	UserID string `uri:"user_id" validate:"required"`
}

type UpdateCurrentUserRequest struct {
	DisplayName string `json:"display_name" validate:"required,notblank,max=50"`
	AvatarURL   string `json:"avatar_url" validate:"omitempty,url"`
	Email       string `json:"email" validate:"required,email,max=100"`
	Password    string `json:"password" validate:"omitempty,notblank,min=8"` // Password is optional in update
}
