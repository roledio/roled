package web

import (
	"github.com/gofiber/fiber/v3"
	"github.com/roledio/roled/auth/internal/configs"
	"github.com/roledio/roled/auth/internal/repositories"
	"github.com/roledio/roled/auth/internal/services/authorize"
	"github.com/roledio/roled/auth/internal/services/branding"
	"github.com/roledio/roled/auth/internal/services/member"
	"github.com/roledio/roled/auth/internal/services/projectuser"
	"github.com/roledio/roled/auth/pkg/redis"
)

type Dependencies struct {
	Registry           repositories.Registry
	Redis              redis.Service
	AuthorizeService   authorize.Service
	ProjectUserService projectuser.Service
	MemberService      member.Service
	BrandingService    branding.Service
}

type handler struct {
	app                *fiber.App
	defaultConfig      *configs.DefaultConfig
	repo               repositories.Registry
	redisService       redis.Service
	authorizeService   authorize.Service
	projectuserService projectuser.Service
	memberService      member.Service
	brandingService    branding.Service
}

func NewHandler(app *fiber.App, defaultConfig *configs.DefaultConfig, deps *Dependencies) *handler {
	return &handler{
		app:                app,
		defaultConfig:      defaultConfig,
		repo:               deps.Registry,
		redisService:       deps.Redis,
		authorizeService:   deps.AuthorizeService,
		projectuserService: deps.ProjectUserService,
		memberService:      deps.MemberService,
		brandingService:    deps.BrandingService,
	}
}

func (h *handler) SetupRoutes() {
	h.app.Get("/authorize", h.renderAuthorize)
	h.app.Post("/authorize", h.submitAuthorize)

	h.app.Get("/email/verify/:token", h.renderVerifyEmail)

	h.app.Get("/password/forgot", h.renderForgotPassword)
	h.app.Post("/password/forgot", h.submitForgotPassword)
	h.app.Get("/password/reset/:token", h.renderResetPassword)
	h.app.Post("/password/reset/:token", h.submitResetPassword)

	h.app.Get("/member/activate/:token", h.renderActivateMember)
	h.app.Post("/member/activate/:token", h.submitActivateMember)

	h.app.Get("/user/activate/:token", h.renderActivateProjectUser)
	h.app.Post("/user/activate/:token", h.submitActivateProjectUser)

	h.app.Get("/oauth/google", h.handleGoogleOAuth)
	h.app.Get("/oauth/google/callback", h.handleGoogleOAuthCallback)
}
