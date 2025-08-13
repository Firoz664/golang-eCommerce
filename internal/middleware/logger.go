package middleware

import (
	"golang-ecomm/internal/utils"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

func Logger() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		
		requestID := c.Get("X-Request-ID")
		if requestID == "" {
			requestID = uuid.New().String()
		}
		
		c.Set("X-Request-ID", requestID)
		c.Locals("requestID", requestID)

		err := c.Next()

		duration := time.Since(start)
		status := c.Response().StatusCode()

		fields := []zap.Field{
			zap.String("request_id", requestID),
			zap.String("method", c.Method()),
			zap.String("path", c.Path()),
			zap.String("ip", c.IP()),
			zap.String("user_agent", c.Get("User-Agent")),
			zap.Int("status", status),
			zap.Duration("duration", duration),
			zap.Int("size", len(c.Response().Body())),
		}

		if userID := c.Locals("userID"); userID != nil {
			fields = append(fields, zap.String("user_id", userID.(string)))
		}

		message := "HTTP Request"
		if err != nil {
			fields = append(fields, zap.Error(err))
			message = "HTTP Request Error"
		}

		if status >= 400 {
			utils.Error(message, fields...)
		} else {
			utils.Info(message, fields...)
		}

		return err
	}
}