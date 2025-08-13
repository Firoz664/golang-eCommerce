package middleware

import (
	"golang-ecomm/internal/models"
	"golang-ecomm/internal/utils"
	"strings"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

func ErrorHandler() fiber.ErrorHandler {
	return func(c *fiber.Ctx, err error) error {
		code := fiber.StatusInternalServerError
		errorType := "internal_server_error"
		message := "Internal server error"

		if e, ok := err.(*fiber.Error); ok {
			code = e.Code
			message = e.Message
			
			switch code {
			case fiber.StatusBadRequest:
				errorType = "bad_request"
			case fiber.StatusUnauthorized:
				errorType = "unauthorized"
			case fiber.StatusForbidden:
				errorType = "forbidden"
			case fiber.StatusNotFound:
				errorType = "not_found"
			case fiber.StatusConflict:
				errorType = "conflict"
			case fiber.StatusTooManyRequests:
				errorType = "too_many_requests"
			case fiber.StatusUnprocessableEntity:
				errorType = "validation_error"
			}
		} else {
			if strings.Contains(err.Error(), "not found") {
				code = fiber.StatusNotFound
				errorType = "not_found"
				message = err.Error()
			} else if strings.Contains(err.Error(), "already exists") {
				code = fiber.StatusConflict
				errorType = "conflict"
				message = err.Error()
			} else if strings.Contains(err.Error(), "validation failed") {
				code = fiber.StatusUnprocessableEntity
				errorType = "validation_error"
				message = err.Error()
			} else if strings.Contains(err.Error(), "invalid credentials") {
				code = fiber.StatusUnauthorized
				errorType = "unauthorized"
				message = err.Error()
			} else {
				message = err.Error()
			}
		}

		requestID := c.Locals("requestID")
		if requestID == nil {
			requestID = "unknown"
		}

		utils.Error("Request error", 
			zap.String("request_id", requestID.(string)),
			zap.String("method", c.Method()),
			zap.String("path", c.Path()),
			zap.Int("status", code),
			zap.Error(err),
		)

		response := &models.ErrorResponse{
			Error:   errorType,
			Message: message,
		}

		return c.Status(code).JSON(response)
	}
}