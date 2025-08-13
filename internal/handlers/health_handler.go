package handlers

import (
	"golang-ecomm/internal/database"
	"golang-ecomm/internal/models"
	"golang-ecomm/pkg/cache"
	"time"

	"github.com/gofiber/fiber/v2"
)

type HealthHandler struct {
	mongoDB     *database.MongoDB
	redisClient *cache.RedisClient
}

func NewHealthHandler(mongoDB *database.MongoDB, redisClient *cache.RedisClient) *HealthHandler {
	return &HealthHandler{
		mongoDB:     mongoDB,
		redisClient: redisClient,
	}
}

func (h *HealthHandler) Health(c *fiber.Ctx) error {
	response := &models.HealthResponse{
		Status:    "healthy",
		Timestamp: time.Now(),
		Checks:    make(map[string]interface{}),
	}

	mongoStatus := "healthy"
	if err := h.mongoDB.Ping(); err != nil {
		mongoStatus = "unhealthy"
		response.Status = "unhealthy"
		response.Checks["mongodb_error"] = err.Error()
	}
	response.Checks["mongodb"] = mongoStatus

	redisStatus := "healthy"
	if err := h.redisClient.Ping(); err != nil {
		redisStatus = "unhealthy"
		response.Status = "unhealthy"
		response.Checks["redis_error"] = err.Error()
	}
	response.Checks["redis"] = redisStatus

	statusCode := fiber.StatusOK
	if response.Status == "unhealthy" {
		statusCode = fiber.StatusServiceUnavailable
	}

	return c.Status(statusCode).JSON(response)
}