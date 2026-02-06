package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/minisource/storage/internal/storage"
)

// HealthHandler handles health check requests
type HealthHandler struct {
	storageManager *storage.Manager
}

// NewHealthHandler creates a new HealthHandler
func NewHealthHandler(storageManager *storage.Manager) *HealthHandler {
	return &HealthHandler{storageManager: storageManager}
}

// Health returns the overall health status
// @Summary Health check
// @Description Get the overall health status
// @Tags health
// @Produce json
// @Success 200 {object} Response
// @Router /health [get]
func (h *HealthHandler) Health(c *fiber.Ctx) error {
	return SuccessResponse(c, fiber.Map{
		"status":  "healthy",
		"service": "storage-service",
	})
}

// Ready returns the readiness status
// @Summary Readiness check
// @Description Check if the service is ready to accept requests
// @Tags health
// @Produce json
// @Success 200 {object} Response
// @Failure 503 {object} Response
// @Router /ready [get]
func (h *HealthHandler) Ready(c *fiber.Ctx) error {
	// Check storage providers
	results := h.storageManager.HealthCheck(c.Context())

	allHealthy := true
	for _, err := range results {
		if err != nil {
			allHealthy = false
			break
		}
	}

	if !allHealthy {
		return ErrorResponse(c, fiber.StatusServiceUnavailable, "Storage provider not ready")
	}

	return SuccessResponse(c, fiber.Map{
		"status": "ready",
	})
}

// Live returns the liveness status
// @Summary Liveness check
// @Description Check if the service is alive
// @Tags health
// @Produce json
// @Success 200 {object} Response
// @Router /live [get]
func (h *HealthHandler) Live(c *fiber.Ctx) error {
	return SuccessResponse(c, fiber.Map{
		"status": "alive",
	})
}

// StorageHealth returns detailed storage health
// @Summary Storage health
// @Description Get detailed storage provider health
// @Tags health
// @Produce json
// @Success 200 {object} Response
// @Router /health/storage [get]
func (h *HealthHandler) StorageHealth(c *fiber.Ctx) error {
	results := h.storageManager.HealthCheck(c.Context())

	providerStatus := make(map[string]interface{})
	for name, err := range results {
		if err != nil {
			providerStatus[name] = fiber.Map{
				"status": "unhealthy",
				"error":  err.Error(),
			}
		} else {
			providerStatus[name] = fiber.Map{
				"status": "healthy",
			}
		}
	}

	return SuccessResponse(c, fiber.Map{
		"providers": providerStatus,
	})
}
