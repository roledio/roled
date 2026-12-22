package main

import (
	"github.com/roledio/roled/auth/internal/handlers/api"
	"github.com/roledio/roled/auth/internal/handlers/web"
	"github.com/roledio/roled/auth/internal/repositories"
	"github.com/roledio/roled/auth/pkg/redis"
)

func newApiHandlerDeps(registry repositories.Registry, redis redis.Service, services *Services) *api.Dependencies {
	return &api.Dependencies{
		Registry:               registry,
		Redis:                  redis,
		ProjectService:         services.ProjectService,
		OAuthConnectionService: services.OAuthConnectionService,
		TokenService:           services.TokenService,
		AccountService:         services.AccountService,
		MemberService:          services.MemberService,
		UploadService:          services.UploadService,
		ClientService:          services.ClientService,
		ResourceService:        services.ResourceService,
		RoleService:            services.RoleService,
		ProjectUserService:     services.ProjectUserService,
		PermissionService:      services.PermissionService,
		BrandingService:        services.BrandingService,
		UserService:            services.UserService,
	}
}

func newWebHandlerDeps(registry repositories.Registry, redis redis.Service, services *Services) *web.Dependencies {
	return &web.Dependencies{
		Registry:           registry,
		Redis:              redis,
		AuthorizeService:   services.AuthorizeService,
		ProjectUserService: services.ProjectUserService,
		MemberService:      services.MemberService,
		BrandingService:    services.BrandingService,
	}
}
