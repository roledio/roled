package api

import (
	"github.com/gofiber/fiber/v3"
	"github.com/roledio/roled/auth/internal/models"
	"github.com/roledio/roled/auth/pkg/utils/requestutil"
	"github.com/roledio/roled/auth/pkg/utils/responseutil"
)

func (h *handler) getUsers(c fiber.Ctx) error {
	var req models.GetUsersRequest
	if err := requestutil.BindAndValidate(c, &req); err != nil {
		return responseutil.SendError(c, err)
	}
	users, total, err := h.userService.GetUsers(c.Context(), &req)
	if err != nil {
		return responseutil.SendError(c, err)
	}
	return responseutil.SendSuccessWithPagination(c, users, responseutil.Paginate(req.PageRequest, len(users), total))
}

func (h *handler) getUserDetails(c fiber.Ctx) error {
	var req models.GetUserDetailsRequest
	if err := requestutil.BindAndValidate(c, &req); err != nil {
		return responseutil.SendError(c, err)
	}
	user, err := h.userService.GetUserDetails(c.Context(), &req)
	if err != nil {
		return responseutil.SendError(c, err)
	}
	return responseutil.SendSuccess(c, user)
}

func (h *handler) createUser(c fiber.Ctx) error {
	var req models.CreateUserRequest
	if err := requestutil.BindAndValidate(c, &req); err != nil {
		return responseutil.SendError(c, err)
	}
	user, err := h.userService.CreateUser(c.Context(), &req)
	if err != nil {
		return responseutil.SendError(c, err)
	}
	return responseutil.SendSuccess(c, user)
}

func (h *handler) updateUser(c fiber.Ctx) error {
	var req models.UpdateUserRequest
	if err := requestutil.BindAndValidate(c, &req); err != nil {
		return responseutil.SendError(c, err)
	}
	user, err := h.userService.UpdateUser(c.Context(), &req)
	if err != nil {
		return responseutil.SendError(c, err)
	}
	return responseutil.SendSuccess(c, user)
}

func (h *handler) deleteUser(c fiber.Ctx) error {
	var req models.GetUserDetailsRequest
	if err := requestutil.BindAndValidate(c, &req); err != nil {
		return responseutil.SendError(c, err)
	}
	if err := h.userService.DeleteUser(c.Context(), &req); err != nil {
		return responseutil.SendError(c, err)
	}
	return responseutil.SendSuccess(c, nil)
}
