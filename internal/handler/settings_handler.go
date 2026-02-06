package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/minisource/storage/internal/models"
	"github.com/minisource/storage/internal/service"
)

// SettingsHandler handles settings HTTP requests
type SettingsHandler struct {
	settingsService *service.SettingsService
}

// NewSettingsHandler creates a new SettingsHandler
func NewSettingsHandler(settingsService *service.SettingsService) *SettingsHandler {
	return &SettingsHandler{settingsService: settingsService}
}

// Create creates a new setting
// @Summary Create a setting
// @Description Create a new setting
// @Tags settings
// @Accept json
// @Produce json
// @Param request body models.CreateSettingRequest true "Create request"
// @Success 201 {object} Response
// @Failure 400 {object} Response
// @Router /api/v1/settings [post]
func (h *SettingsHandler) Create(c *fiber.Ctx) error {
	tenantID, err := uuid.Parse(c.Get("X-Tenant-ID"))
	if err != nil {
		return BadRequestResponse(c, "Invalid tenant ID")
	}

	var req models.CreateSettingRequest
	if err := c.BodyParser(&req); err != nil {
		return BadRequestResponse(c, "Invalid request body")
	}

	req.TenantID = tenantID

	if req.Key == "" {
		return BadRequestResponse(c, "Key is required")
	}

	setting, err := h.settingsService.Create(c.Context(), req)
	if err != nil {
		return InternalServerErrorResponse(c, err.Error())
	}

	return CreatedResponse(c, setting)
}

// GetByKey retrieves a setting by key
// @Summary Get setting by key
// @Description Get a setting by its key
// @Tags settings
// @Produce json
// @Param key path string true "Setting key"
// @Success 200 {object} Response
// @Failure 404 {object} Response
// @Router /api/v1/settings/key/{key} [get]
func (h *SettingsHandler) GetByKey(c *fiber.Ctx) error {
	tenantID, err := uuid.Parse(c.Get("X-Tenant-ID"))
	if err != nil {
		return BadRequestResponse(c, "Invalid tenant ID")
	}

	key := c.Params("key")
	if key == "" {
		return BadRequestResponse(c, "Key is required")
	}

	setting, err := h.settingsService.GetByKey(c.Context(), key, tenantID)
	if err != nil {
		return NotFoundResponse(c, "Setting not found")
	}

	return SuccessResponse(c, setting)
}

// Update updates a setting
// @Summary Update a setting
// @Description Update a setting by ID
// @Tags settings
// @Accept json
// @Produce json
// @Param id path string true "Setting ID"
// @Param request body models.UpdateSettingRequest true "Update request"
// @Success 200 {object} Response
// @Failure 400 {object} Response
// @Failure 404 {object} Response
// @Router /api/v1/settings/{id} [patch]
func (h *SettingsHandler) Update(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return BadRequestResponse(c, "Invalid setting ID")
	}

	var req models.UpdateSettingRequest
	if err := c.BodyParser(&req); err != nil {
		return BadRequestResponse(c, "Invalid request body")
	}

	setting, err := h.settingsService.Update(c.Context(), id, req)
	if err != nil {
		return InternalServerErrorResponse(c, err.Error())
	}

	return SuccessResponse(c, setting)
}

// Upsert creates or updates a setting
// @Summary Upsert a setting
// @Description Create or update a setting
// @Tags settings
// @Accept json
// @Produce json
// @Param request body models.CreateSettingRequest true "Setting request"
// @Success 200 {object} Response
// @Failure 400 {object} Response
// @Router /api/v1/settings/upsert [put]
func (h *SettingsHandler) Upsert(c *fiber.Ctx) error {
	tenantID, err := uuid.Parse(c.Get("X-Tenant-ID"))
	if err != nil {
		return BadRequestResponse(c, "Invalid tenant ID")
	}

	var req models.CreateSettingRequest
	if err := c.BodyParser(&req); err != nil {
		return BadRequestResponse(c, "Invalid request body")
	}

	req.TenantID = tenantID

	if req.Key == "" {
		return BadRequestResponse(c, "Key is required")
	}

	setting, err := h.settingsService.Upsert(c.Context(), req)
	if err != nil {
		return InternalServerErrorResponse(c, err.Error())
	}

	return SuccessResponse(c, setting)
}

// Delete deletes a setting
// @Summary Delete a setting
// @Description Delete a setting by ID
// @Tags settings
// @Param id path string true "Setting ID"
// @Success 204
// @Failure 404 {object} Response
// @Router /api/v1/settings/{id} [delete]
func (h *SettingsHandler) Delete(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return BadRequestResponse(c, "Invalid setting ID")
	}

	if err := h.settingsService.Delete(c.Context(), id); err != nil {
		return InternalServerErrorResponse(c, err.Error())
	}

	return NoContentResponse(c)
}

// List lists all settings
// @Summary List settings
// @Description List all settings for the tenant
// @Tags settings
// @Produce json
// @Param prefix query string false "Filter by key prefix"
// @Success 200 {object} Response
// @Router /api/v1/settings [get]
func (h *SettingsHandler) List(c *fiber.Ctx) error {
	tenantID, err := uuid.Parse(c.Get("X-Tenant-ID"))
	if err != nil {
		return BadRequestResponse(c, "Invalid tenant ID")
	}

	prefix := c.Query("prefix")

	var settings []models.SettingResponse
	if prefix != "" {
		settings, err = h.settingsService.ListByPrefix(c.Context(), prefix, tenantID)
	} else {
		settings, err = h.settingsService.List(c.Context(), tenantID)
	}

	if err != nil {
		return InternalServerErrorResponse(c, err.Error())
	}

	return SuccessResponse(c, settings)
}

// GetStorageUsage retrieves storage usage
// @Summary Get storage usage
// @Description Get storage usage for the tenant
// @Tags settings
// @Produce json
// @Success 200 {object} Response
// @Router /api/v1/settings/usage [get]
func (h *SettingsHandler) GetStorageUsage(c *fiber.Ctx) error {
	tenantID, err := uuid.Parse(c.Get("X-Tenant-ID"))
	if err != nil {
		return BadRequestResponse(c, "Invalid tenant ID")
	}

	usage, err := h.settingsService.GetStorageUsage(c.Context(), tenantID)
	if err != nil {
		return InternalServerErrorResponse(c, err.Error())
	}

	return SuccessResponse(c, usage)
}
