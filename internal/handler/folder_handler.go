package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/minisource/storage/internal/models"
	"github.com/minisource/storage/internal/service"
)

// FolderHandler handles folder-related HTTP requests
type FolderHandler struct {
	folderService *service.FolderService
}

// NewFolderHandler creates a new FolderHandler
func NewFolderHandler(folderService *service.FolderService) *FolderHandler {
	return &FolderHandler{folderService: folderService}
}

// Create creates a new folder
// @Summary Create a folder
// @Description Create a new folder
// @Tags folders
// @Accept json
// @Produce json
// @Param request body models.CreateFolderRequest true "Create request"
// @Success 201 {object} Response
// @Failure 400 {object} Response
// @Failure 409 {object} Response
// @Router /api/v1/folders [post]
func (h *FolderHandler) Create(c *fiber.Ctx) error {
	tenantID, err := uuid.Parse(c.Get("X-Tenant-ID"))
	if err != nil {
		return BadRequestResponse(c, "Invalid tenant ID")
	}

	userID, err := uuid.Parse(c.Get("X-User-ID"))
	if err != nil {
		return BadRequestResponse(c, "Invalid user ID")
	}

	var req models.CreateFolderRequest
	if err := c.BodyParser(&req); err != nil {
		return BadRequestResponse(c, "Invalid request body")
	}

	req.TenantID = tenantID
	req.CreatedBy = userID

	if req.Name == "" {
		return BadRequestResponse(c, "Name is required")
	}

	folder, err := h.folderService.Create(c.Context(), req)
	if err != nil {
		if err.Error() == "folder with name '"+req.Name+"' already exists" {
			return ConflictResponse(c, err.Error())
		}
		return InternalServerErrorResponse(c, err.Error())
	}

	return CreatedResponse(c, folder)
}

// Get retrieves a folder by ID
// @Summary Get a folder
// @Description Get folder by ID
// @Tags folders
// @Produce json
// @Param id path string true "Folder ID"
// @Success 200 {object} Response
// @Failure 404 {object} Response
// @Router /api/v1/folders/{id} [get]
func (h *FolderHandler) Get(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return BadRequestResponse(c, "Invalid folder ID")
	}

	tenantID, err := uuid.Parse(c.Get("X-Tenant-ID"))
	if err != nil {
		return BadRequestResponse(c, "Invalid tenant ID")
	}

	folder, err := h.folderService.GetByIDAndTenant(c.Context(), id, tenantID)
	if err != nil {
		return NotFoundResponse(c, "Folder not found")
	}

	return SuccessResponse(c, folder)
}

// Update updates a folder
// @Summary Update a folder
// @Description Update folder metadata
// @Tags folders
// @Accept json
// @Produce json
// @Param id path string true "Folder ID"
// @Param request body models.UpdateFolderRequest true "Update request"
// @Success 200 {object} Response
// @Failure 400 {object} Response
// @Failure 404 {object} Response
// @Router /api/v1/folders/{id} [patch]
func (h *FolderHandler) Update(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return BadRequestResponse(c, "Invalid folder ID")
	}

	tenantID, err := uuid.Parse(c.Get("X-Tenant-ID"))
	if err != nil {
		return BadRequestResponse(c, "Invalid tenant ID")
	}

	var req models.UpdateFolderRequest
	if err := c.BodyParser(&req); err != nil {
		return BadRequestResponse(c, "Invalid request body")
	}

	folder, err := h.folderService.Update(c.Context(), id, tenantID, req)
	if err != nil {
		return InternalServerErrorResponse(c, err.Error())
	}

	return SuccessResponse(c, folder)
}

// Delete deletes a folder
// @Summary Delete a folder
// @Description Delete a folder and its contents
// @Tags folders
// @Param id path string true "Folder ID"
// @Success 204
// @Failure 404 {object} Response
// @Router /api/v1/folders/{id} [delete]
func (h *FolderHandler) Delete(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return BadRequestResponse(c, "Invalid folder ID")
	}

	tenantID, err := uuid.Parse(c.Get("X-Tenant-ID"))
	if err != nil {
		return BadRequestResponse(c, "Invalid tenant ID")
	}

	if err := h.folderService.Delete(c.Context(), id, tenantID); err != nil {
		return InternalServerErrorResponse(c, err.Error())
	}

	return NoContentResponse(c)
}

// List lists folders
// @Summary List folders
// @Description List folders with filters
// @Tags folders
// @Produce json
// @Param parent_id query string false "Parent folder ID"
// @Param name query string false "Filter by name"
// @Param page query int false "Page number"
// @Param page_size query int false "Page size"
// @Success 200 {object} Response
// @Router /api/v1/folders [get]
func (h *FolderHandler) List(c *fiber.Ctx) error {
	tenantID, err := uuid.Parse(c.Get("X-Tenant-ID"))
	if err != nil {
		return BadRequestResponse(c, "Invalid tenant ID")
	}

	filter := models.FolderFilter{
		TenantID:  tenantID,
		Name:      c.Query("name"),
		SortBy:    c.Query("sort_by", "name"),
		SortOrder: c.Query("sort_order", "asc"),
		Page:      c.QueryInt("page", 1),
		PageSize:  c.QueryInt("page_size", 20),
	}

	if parentIDStr := c.Query("parent_id"); parentIDStr != "" {
		parentID, err := uuid.Parse(parentIDStr)
		if err == nil {
			filter.ParentID = &parentID
		}
	}

	result, err := h.folderService.List(c.Context(), filter)
	if err != nil {
		return InternalServerErrorResponse(c, err.Error())
	}

	return SuccessResponse(c, result)
}

// GetTree gets the folder tree
// @Summary Get folder tree
// @Description Get folder tree structure
// @Tags folders
// @Produce json
// @Param parent_id query string false "Parent folder ID (null for root)"
// @Param depth query int false "Tree depth (-1 for unlimited)"
// @Success 200 {object} Response
// @Router /api/v1/folders/tree [get]
func (h *FolderHandler) GetTree(c *fiber.Ctx) error {
	tenantID, err := uuid.Parse(c.Get("X-Tenant-ID"))
	if err != nil {
		return BadRequestResponse(c, "Invalid tenant ID")
	}

	var parentID *uuid.UUID
	if parentIDStr := c.Query("parent_id"); parentIDStr != "" {
		id, err := uuid.Parse(parentIDStr)
		if err == nil {
			parentID = &id
		}
	}

	depth := c.QueryInt("depth", -1)

	tree, err := h.folderService.GetTree(c.Context(), parentID, tenantID, depth)
	if err != nil {
		return InternalServerErrorResponse(c, err.Error())
	}

	return SuccessResponse(c, tree)
}

// GetBreadcrumb gets the breadcrumb path
// @Summary Get folder breadcrumb
// @Description Get the breadcrumb path for a folder
// @Tags folders
// @Produce json
// @Param id path string true "Folder ID"
// @Success 200 {object} Response
// @Failure 404 {object} Response
// @Router /api/v1/folders/{id}/breadcrumb [get]
func (h *FolderHandler) GetBreadcrumb(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return BadRequestResponse(c, "Invalid folder ID")
	}

	breadcrumb, err := h.folderService.GetBreadcrumb(c.Context(), id)
	if err != nil {
		return NotFoundResponse(c, "Folder not found")
	}

	return SuccessResponse(c, breadcrumb)
}

// GetContents gets folder contents
// @Summary Get folder contents
// @Description Get files and subfolders in a folder
// @Tags folders
// @Produce json
// @Param id path string false "Folder ID (null for root)"
// @Success 200 {object} Response
// @Router /api/v1/folders/{id}/contents [get]
func (h *FolderHandler) GetContents(c *fiber.Ctx) error {
	tenantID, err := uuid.Parse(c.Get("X-Tenant-ID"))
	if err != nil {
		return BadRequestResponse(c, "Invalid tenant ID")
	}

	var folderID *uuid.UUID
	if idStr := c.Params("id"); idStr != "" && idStr != "root" {
		id, err := uuid.Parse(idStr)
		if err == nil {
			folderID = &id
		}
	}

	contents, err := h.folderService.GetContents(c.Context(), folderID, tenantID)
	if err != nil {
		return InternalServerErrorResponse(c, err.Error())
	}

	return SuccessResponse(c, contents)
}

// Move moves a folder
// @Summary Move a folder
// @Description Move a folder to a new parent
// @Tags folders
// @Accept json
// @Produce json
// @Param id path string true "Folder ID"
// @Success 200 {object} Response
// @Failure 400 {object} Response
// @Failure 404 {object} Response
// @Router /api/v1/folders/{id}/move [post]
func (h *FolderHandler) Move(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return BadRequestResponse(c, "Invalid folder ID")
	}

	tenantID, err := uuid.Parse(c.Get("X-Tenant-ID"))
	if err != nil {
		return BadRequestResponse(c, "Invalid tenant ID")
	}

	var req struct {
		ParentID *uuid.UUID `json:"parent_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return BadRequestResponse(c, "Invalid request body")
	}

	folder, err := h.folderService.Move(c.Context(), id, tenantID, req.ParentID)
	if err != nil {
		return InternalServerErrorResponse(c, err.Error())
	}

	return SuccessResponse(c, folder)
}
