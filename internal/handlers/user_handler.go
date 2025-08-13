package handlers

import (
	"golang-ecomm/internal/middleware"
	"golang-ecomm/internal/models"
	"golang-ecomm/internal/services"

	"github.com/gofiber/fiber/v2"
)

type UserHandler struct {
	userService services.UserService
}

func NewUserHandler(userService services.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

func (h *UserHandler) GetMe(c *fiber.Ctx) error {
	userID := middleware.GetUserIDFromContext(c)

	user, err := h.userService.GetUserByID(c.Context(), userID)
	if err != nil {
		return err
	}

	return c.JSON(&models.SuccessResponse{
		Message: "User retrieved successfully",
		Data:    user,
	})
}