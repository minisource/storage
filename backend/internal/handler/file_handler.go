package handler

import (
	"io"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/minisource/storage/api/middleware"
	"github.com/minisource/storage/internal/models"
	"github.com/minisource/storage/internal/service"
)

// FileHandler handles file-related HTTP requests
type FileHandler struct {
	fileService   *service.FileService
	folderService *service.FolderService
}

// NewFileHandler creates a new FileHandler
func NewFileHandler(fileService *service.FileService, folderService *service.FolderService) *FileHandler {
	return &FileHandler{
		fileService:   fileService,
		folderService: folderService,
	}
}

// Upload handles file upload
// @Summary Upload a file
// @Description Upload a new file to storage
// @Tags files
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true "File to upload"
// @Param folder_id formData string false "Folder ID"
// @Success 201 {object} Response
// @Failure 400 {object} Response
// @Failure 500 {object} Response
// @Router /api/v1/files [post]
func (h *FileHandler) Upload(c *fiber.Ctx) error {
	// Get tenant and user from context (set by auth middleware)
	tenantID, err := uuid.Parse(c.Get("X-Tenant-ID"))
	if err != nil {
		return BadRequestResponse(c, "Invalid tenant ID")
	}

	userID, err := uuid.Parse(c.Get("X-User-ID"))
	if err != nil {
		return BadRequestResponse(c, "Invalid user ID")
	}

	// Get application code from context/middleware
	applicationCode := middleware.GetApplicationCode(c)

	// Get file from form
	file, err := c.FormFile("file")
	if err != nil {
		return BadRequestResponse(c, "No file provided")
	}

	// Get folder ID if provided
	var folderID *uuid.UUID
	if folderIDStr := c.FormValue("folder_id"); folderIDStr != "" {
		id, err := uuid.Parse(folderIDStr)
		if err != nil {
			return BadRequestResponse(c, "Invalid folder ID")
		}
		folderID = &id
	}

	// Get optional category, entity info from form
	category := c.FormValue("category")
	entityType := c.FormValue("entity_type")

	visibilityStr := c.FormValue("visibility")
	visibility := models.VisibilityPrivate
	if visibilityStr != "" {
		visibility = models.FileVisibility(visibilityStr)
	}

	var entityID *uuid.UUID
	if entityIDStr := c.FormValue("entity_id"); entityIDStr != "" {
		id, err := uuid.Parse(entityIDStr)
		if err != nil {
			return BadRequestResponse(c, "Invalid entity ID")
		}
		entityID = &id
	}

	// Upload file
	result, err := h.fileService.Upload(c.Context(), tenantID, userID, folderID, file, applicationCode)
	if err != nil {
		return InternalServerErrorResponse(c, err.Error())
	}

	// Set category/entity/visibility after upload if provided
	if category != "" || entityType != "" || entityID != nil || visibility != models.VisibilityPrivate {
		updateReq := models.UpdateFileRequest{}
		if category != "" {
			updateReq.Category = &category
		}
		if entityType != "" {
			updateReq.EntityType = &entityType
		}
		if entityID != nil {
			updateReq.EntityID = entityID
		}
		if visibility != models.VisibilityPrivate {
			updateReq.Visibility = &visibility
		}
		// Apply updates
		if updated, err := h.fileService.Update(c.Context(), result.ID, tenantID, updateReq); err == nil {
			result = updated
		}
	}

	return CreatedResponse(c, result)
}

// Get retrieves a file by ID
// @Summary Get a file
// @Description Get file metadata by ID
// @Tags files
// @Produce json
// @Param id path string true "File ID"
// @Success 200 {object} Response
// @Failure 404 {object} Response
// @Router /api/v1/files/{id} [get]
func (h *FileHandler) Get(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return BadRequestResponse(c, "Invalid file ID")
	}

	tenantID, err := uuid.Parse(c.Get("X-Tenant-ID"))
	if err != nil {
		return BadRequestResponse(c, "Invalid tenant ID")
	}

	file, err := h.fileService.GetByIDAndTenant(c.Context(), id, tenantID)
	if err != nil {
		return NotFoundResponse(c, "File not found")
	}

	// Don't expose internal storage key
	file.StorageKey = ""

	return SuccessResponse(c, file)
}

// Download downloads a file
// @Summary Download a file
// @Description Download a file by ID
// @Tags files
// @Produce octet-stream
// @Param id path string true "File ID"
// @Param w query int false "Width (for images)"
// @Param h query int false "Height (for images)"
// @Param q query int false "Quality (for images, 1-100)"
// @Param f query string false "Format (jpeg, png, webp)"
// @Param fit query string false "Fit mode (contain, cover, fill)"
// @Success 200 {file} binary
// @Failure 404 {object} Response
// @Router /api/v1/files/{id}/download [get]
func (h *FileHandler) Download(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return BadRequestResponse(c, "Invalid file ID")
	}

	tenantID, err := uuid.Parse(c.Get("X-Tenant-ID"))
	if err != nil {
		return BadRequestResponse(c, "Invalid tenant ID")
	}

	// Check for image transform parameters
	transform := models.ImageTransformRequest{
		Width:     c.QueryInt("w", 0),
		Height:    c.QueryInt("h", 0),
		Quality:   c.QueryInt("q", 0),
		Format:    c.Query("f", ""),
		Fit:       c.Query("fit", ""),
		Blur:      c.QueryInt("blur", 0),
		Sharpen:   c.QueryBool("sharpen", false),
		Grayscale: c.QueryBool("grayscale", false),
		Flip:      c.QueryBool("flip", false),
		Flop:      c.QueryBool("flop", false),
		Rotate:    c.QueryInt("rotate", 0),
	}

	// If transform parameters exist, process image
	if transform.Width > 0 || transform.Height > 0 || transform.Format != "" || transform.Quality > 0 {
		data, mimeType, err := h.fileService.DownloadWithTransform(c.Context(), id, tenantID, transform)
		if err != nil {
			return NotFoundResponse(c, "File not found")
		}

		c.Set("Content-Type", mimeType)
		c.Set("Content-Disposition", "inline")
		return c.Send(data)
	}

	// Regular download (tenant-aware)
	reader, file, err := h.fileService.Download(c.Context(), id, tenantID)
	if err != nil {
		return NotFoundResponse(c, "File not found")
	}
	defer reader.Close()

	c.Set("Content-Type", file.MimeType)
	c.Set("Content-Disposition", "attachment; filename=\""+file.Name+"\"")
	c.Set("Content-Length", strconv.FormatInt(file.Size, 10))

	data, _ := io.ReadAll(reader)
	return c.Send(data)
}

// GetThumbnail retrieves a file thumbnail
// @Summary Get file thumbnail
// @Description Get a thumbnail for an image file
// @Tags files
// @Produce image/*
// @Param id path string true "File ID"
// @Param size query int false "Thumbnail size"
// @Success 200 {file} binary
// @Failure 404 {object} Response
// @Router /api/v1/files/{id}/thumbnail [get]
func (h *FileHandler) GetThumbnail(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return BadRequestResponse(c, "Invalid file ID")
	}

	tenantID, err := uuid.Parse(c.Get("X-Tenant-ID"))
	if err != nil {
		return BadRequestResponse(c, "Invalid tenant ID")
	}

	size := c.QueryInt("size", 256)

	reader, thumb, err := h.fileService.GetThumbnail(c.Context(), id, tenantID, size)
	if err != nil {
		return NotFoundResponse(c, "Thumbnail not found")
	}
	defer reader.Close()

	c.Set("Content-Type", "image/"+thumb.Format)
	c.Set("Content-Length", strconv.FormatInt(thumb.Size, 10))
	c.Set("Cache-Control", "public, max-age=86400")

	data, _ := io.ReadAll(reader)
	return c.Send(data)
}

// Update updates a file
// @Summary Update a file
// @Description Update file metadata
// @Tags files
// @Accept json
// @Produce json
// @Param id path string true "File ID"
// @Param request body models.UpdateFileRequest true "Update request"
// @Success 200 {object} Response
// @Failure 400 {object} Response
// @Failure 404 {object} Response
// @Router /api/v1/files/{id} [patch]
func (h *FileHandler) Update(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return BadRequestResponse(c, "Invalid file ID")
	}

	tenantID, err := uuid.Parse(c.Get("X-Tenant-ID"))
	if err != nil {
		return BadRequestResponse(c, "Invalid tenant ID")
	}

	var req models.UpdateFileRequest
	if err := c.BodyParser(&req); err != nil {
		return BadRequestResponse(c, "Invalid request body")
	}

	file, err := h.fileService.Update(c.Context(), id, tenantID, req)
	if err != nil {
		return InternalServerErrorResponse(c, err.Error())
	}

	// Don't expose internal storage key
	file.StorageKey = ""

	return SuccessResponse(c, file)
}

// Delete deletes a file
// @Summary Delete a file
// @Description Delete a file by ID
// @Tags files
// @Param id path string true "File ID"
// @Success 204
// @Failure 404 {object} Response
// @Router /api/v1/files/{id} [delete]
func (h *FileHandler) Delete(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return BadRequestResponse(c, "Invalid file ID")
	}

	tenantID, err := uuid.Parse(c.Get("X-Tenant-ID"))
	if err != nil {
		return BadRequestResponse(c, "Invalid tenant ID")
	}

	if err := h.fileService.Delete(c.Context(), id, tenantID); err != nil {
		return InternalServerErrorResponse(c, err.Error())
	}

	return NoContentResponse(c)
}

// List lists files
// @Summary List files
// @Description List files with filters
// @Tags files
// @Produce json
// @Param folder_id query string false "Folder ID"
// @Param name query string false "Filter by name"
// @Param mime_type query string false "Filter by mime type"
// @Param file_type query string false "Filter by file type (image, video, audio, document)"
// @Param page query int false "Page number"
// @Param page_size query int false "Page size"
// @Param sort_by query string false "Sort by (name, size, created_at)"
// @Param sort_order query string false "Sort order (asc, desc)"
// @Success 200 {object} Response
// @Router /api/v1/files [get]
func (h *FileHandler) List(c *fiber.Ctx) error {
	tenantID, err := uuid.Parse(c.Get("X-Tenant-ID"))
	if err != nil {
		return BadRequestResponse(c, "Invalid tenant ID")
	}

	filter := models.FileFilter{
		TenantID:        tenantID,
		ApplicationCode: c.Query("application_code", ""),
		Name:            c.Query("name"),
		MimeType:        c.Query("mime_type"),
		FileType:        c.Query("file_type"),
		Category:        c.Query("category"),
		EntityType:      c.Query("entity_type"),
		SortBy:          c.Query("sort_by", "created_at"),
		SortOrder:       c.Query("sort_order", "desc"),
		Page:            c.QueryInt("page", 1),
		PageSize:        c.QueryInt("page_size", 20),
	}

	if folderIDStr := c.Query("folder_id"); folderIDStr != "" {
		folderID, err := uuid.Parse(folderIDStr)
		if err == nil {
			filter.FolderID = &folderID
		}
	}

	if entityIDStr := c.Query("entity_id"); entityIDStr != "" {
		entityID, err := uuid.Parse(entityIDStr)
		if err == nil {
			filter.EntityID = &entityID
		}
	}

	if visibilityStr := c.Query("visibility"); visibilityStr != "" {
		v := models.FileVisibility(visibilityStr)
		filter.Visibility = &v
	}

	if statusStr := c.Query("status"); statusStr != "" {
		s := models.FileStatus(statusStr)
		filter.Status = &s
	}

	result, err := h.fileService.List(c.Context(), filter)
	if err != nil {
		return InternalServerErrorResponse(c, err.Error())
	}

	return SuccessResponse(c, result)
}

// GetURL gets a URL for a file
// @Summary Get file URL
// @Description Get a download URL for a file
// @Tags files
// @Produce json
// @Param id path string true "File ID"
// @Param expires query int false "Expiration in seconds"
// @Success 200 {object} Response
// @Failure 404 {object} Response
// @Router /api/v1/files/{id}/url [get]
func (h *FileHandler) GetURL(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return BadRequestResponse(c, "Invalid file ID")
	}

	tenantID, err := uuid.Parse(c.Get("X-Tenant-ID"))
	if err != nil {
		return BadRequestResponse(c, "Invalid tenant ID")
	}

	expiresSeconds := c.QueryInt("expires", 3600)
	expires := time.Duration(expiresSeconds) * time.Second

	url, err := h.fileService.GetURL(c.Context(), id, tenantID, expires)
	if err != nil {
		return NotFoundResponse(c, "File not found")
	}

	return SuccessResponse(c, fiber.Map{
		"url":     url,
		"expires": expiresSeconds,
	})
}

// Copy copies a file
// @Summary Copy a file
// @Description Copy a file to a new location
// @Tags files
// @Accept json
// @Produce json
// @Param id path string true "File ID"
// @Success 201 {object} Response
// @Failure 400 {object} Response
// @Failure 404 {object} Response
// @Router /api/v1/files/{id}/copy [post]
func (h *FileHandler) Copy(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return BadRequestResponse(c, "Invalid file ID")
	}

	tenantID, err := uuid.Parse(c.Get("X-Tenant-ID"))
	if err != nil {
		return BadRequestResponse(c, "Invalid tenant ID")
	}

	userID, err := uuid.Parse(c.Get("X-User-ID"))
	if err != nil {
		return BadRequestResponse(c, "Invalid user ID")
	}

	var req struct {
		FolderID *uuid.UUID `json:"folder_id"`
		Name     string     `json:"name"`
	}
	if err := c.BodyParser(&req); err != nil {
		return BadRequestResponse(c, "Invalid request body")
	}

	if req.Name == "" {
		return BadRequestResponse(c, "Name is required")
	}

	file, err := h.fileService.Copy(c.Context(), id, tenantID, userID, req.FolderID, req.Name)
	if err != nil {
		return InternalServerErrorResponse(c, err.Error())
	}

	return CreatedResponse(c, file)
}
