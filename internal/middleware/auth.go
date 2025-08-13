package middleware

import (
	"golang-ecomm/internal/models"
	"golang-ecomm/pkg/auth"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func AuthRequired(jwtManager *auth.JWTManager) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(&models.ErrorResponse{
				Error:   "unauthorized",
				Message: "Authorization header is required",
			})
		}

		token, err := jwtManager.ExtractTokenFromHeader(authHeader)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(&models.ErrorResponse{
				Error:   "unauthorized",
				Message: "Invalid authorization header format",
			})
		}

		claims, err := jwtManager.ValidateAccessToken(token)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(&models.ErrorResponse{
				Error:   "unauthorized",
				Message: "Invalid or expired token",
			})
		}

		c.Locals("userID", claims.UserID)
		c.Locals("userEmail", claims.Email)
		c.Locals("userRole", claims.Role)

		return c.Next()
	}
}

func AdminRequired() fiber.Handler {
	return func(c *fiber.Ctx) error {
		role := c.Locals("userRole")
		if role == nil || role != "admin" {
			return c.Status(fiber.StatusForbidden).JSON(&models.ErrorResponse{
				Error:   "forbidden",
				Message: "Admin access required",
			})
		}

		return c.Next()
	}
}

func GetUserIDFromContext(c *fiber.Ctx) primitive.ObjectID {
	userID := c.Locals("userID")
	if userID == nil {
		return primitive.NilObjectID
	}
	return userID.(primitive.ObjectID)
}

func GetUserEmailFromContext(c *fiber.Ctx) string {
	email := c.Locals("userEmail")
	if email == nil {
		return ""
	}
	return email.(string)
}

func GetUserRoleFromContext(c *fiber.Ctx) string {
	role := c.Locals("userRole")
	if role == nil {
		return ""
	}
	return role.(string)
}