package middleware

import (
	"fmt"
	"golang-ecomm/internal/config"
	"golang-ecomm/internal/models"
	"golang-ecomm/pkg/cache"
	"time"

	"github.com/gofiber/fiber/v2"
)

func RateLimiter(redisClient *cache.RedisClient, cfg *config.Config) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ip := c.IP()
		key := fmt.Sprintf("rate_limit:%s", ip)

		count, err := redisClient.IncrWithExpiry(c.Context(), key, cfg.Security.RateLimitWindow)
		if err != nil {
			return c.Next()
		}

		if count > int64(cfg.Security.RateLimitRequests) {
			return c.Status(fiber.StatusTooManyRequests).JSON(&models.ErrorResponse{
				Error:   "too_many_requests",
				Message: "Rate limit exceeded",
				Details: map[string]interface{}{
					"limit":     cfg.Security.RateLimitRequests,
					"window":    cfg.Security.RateLimitWindow.String(),
					"retryAfter": cfg.Security.RateLimitWindow.Seconds(),
				},
			})
		}

		c.Set("X-RateLimit-Limit", fmt.Sprintf("%d", cfg.Security.RateLimitRequests))
		c.Set("X-RateLimit-Remaining", fmt.Sprintf("%d", cfg.Security.RateLimitRequests-int(count)))
		c.Set("X-RateLimit-Reset", fmt.Sprintf("%d", time.Now().Add(cfg.Security.RateLimitWindow).Unix()))

		return c.Next()
	}
}