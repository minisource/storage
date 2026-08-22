package handler

import (
	"io"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/minisource/storage/internal/models"
	"github.com/minisource/storage/internal/service"
)

// ShareHandler handles file sharing HTTP requests
type ShareHandler struct {
	shareService *service.ShareService
	fileService  *service.FileService
}

// NewShareHandler creates a new ShareHandler
func NewShareHandler(shareService *service.ShareService, fileService *service.FileService) *ShareHandler {
	return &ShareHandler{
		shareService: shareService,
		fileService:  fileService,
	}
}

// Create creates a new file share
// @Summary Create a share
// @Description Create a share link for a file
// @Tags shares
// @Accept json
// @Produce json
// @Param request body models.CreateShareRequest true "Create request"
// @Success 201 {object} Response
// @Failure 400 {object} Response
// @Failure 404 {object} Response
// @Router /api/v1/shares [post]
func (h *ShareHandler) Create(c *fiber.Ctx) error {
	userID, err := uuid.Parse(c.Get("X-User-ID"))
	if err != nil {
		return BadRequestResponse(c, "Invalid user ID")
	}

	var req models.CreateShareRequest
	if err := c.BodyParser(&req); err != nil {
		return BadRequestResponse(c, "Invalid request body")
	}

	req.CreatedBy = userID

	share, err := h.shareService.Create(c.Context(), req)
	if err != nil {
		return InternalServerErrorResponse(c, err.Error())
	}

	return CreatedResponse(c, share)
}

// Get retrieves a share by ID
// @Summary Get a share
// @Description Get share details by ID
// @Tags shares
// @Produce json
// @Param id path string true "Share ID"
// @Success 200 {object} Response
// @Failure 404 {object} Response
// @Router /api/v1/shares/{id} [get]
func (h *ShareHandler) Get(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return BadRequestResponse(c, "Invalid share ID")
	}

	userID, err := uuid.Parse(c.Get("X-User-ID"))
	if err != nil {
		return BadRequestResponse(c, "Invalid user ID")
	}

	share, err := h.shareService.GetByID(c.Context(), id)
	if err != nil {
		return NotFoundResponse(c, "Share not found")
	}

	// IDOR guard: only the creator may read their own share.
	if share.CreatedBy != userID {
		return ForbiddenResponse(c, "Access denied")
	}

	return SuccessResponse(c, share)
}

// GetByFile retrieves shares for a file
// @Summary Get shares by file
// @Description Get all share links for a file
// @Tags shares
// @Produce json
// @Param file_id path string true "File ID"
// @Success 200 {object} Response
// @Router /api/v1/files/{file_id}/shares [get]
func (h *ShareHandler) GetByFile(c *fiber.Ctx) error {
	fileID, err := uuid.Parse(c.Params("file_id"))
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

	// IDOR guard: the file must belong to the caller's tenant.
	if _, err := h.fileService.GetByIDAndTenant(c.Context(), fileID, tenantID); err != nil {
		return NotFoundResponse(c, "File not found")
	}

	shares, err := h.shareService.GetByFile(c.Context(), fileID)
	if err != nil {
		return InternalServerErrorResponse(c, err.Error())
	}

	// Only return shares created by the caller.
	mine := make([]models.ShareResponse, 0, len(shares))
	for _, s := range shares {
		if s.CreatedBy == userID {
			mine = append(mine, s)
		}
	}

	return SuccessResponse(c, mine)
}

// Delete deletes a share
// @Summary Delete a share
// @Description Delete a share link
// @Tags shares
// @Param id path string true "Share ID"
// @Success 204
// @Failure 404 {object} Response
// @Router /api/v1/shares/{id} [delete]
func (h *ShareHandler) Delete(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return BadRequestResponse(c, "Invalid share ID")
	}

	userID, err := uuid.Parse(c.Get("X-User-ID"))
	if err != nil {
		return BadRequestResponse(c, "Invalid user ID")
	}

	// IDOR guard: only the creator may delete their own share.
	share, err := h.shareService.GetByID(c.Context(), id)
	if err != nil {
		return NotFoundResponse(c, "Share not found")
	}
	if share.CreatedBy != userID {
		return ForbiddenResponse(c, "Access denied")
	}

	if err := h.shareService.Delete(c.Context(), id); err != nil {
		return InternalServerErrorResponse(c, err.Error())
	}

	return NoContentResponse(c)
}

// Deactivate deactivates a share
// @Summary Deactivate a share
// @Description Deactivate a share link without deleting
// @Tags shares
// @Param id path string true "Share ID"
// @Success 200 {object} Response
// @Failure 404 {object} Response
// @Router /api/v1/shares/{id}/deactivate [post]
func (h *ShareHandler) Deactivate(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return BadRequestResponse(c, "Invalid share ID")
	}

	userID, err := uuid.Parse(c.Get("X-User-ID"))
	if err != nil {
		return BadRequestResponse(c, "Invalid user ID")
	}

	// IDOR guard: only the creator may deactivate their own share.
	share, err := h.shareService.GetByID(c.Context(), id)
	if err != nil {
		return NotFoundResponse(c, "Share not found")
	}
	if share.CreatedBy != userID {
		return ForbiddenResponse(c, "Access denied")
	}

	if err := h.shareService.Deactivate(c.Context(), id); err != nil {
		return InternalServerErrorResponse(c, err.Error())
	}

	return SuccessMessageResponse(c, "Share deactivated", nil)
}

// ListByCreator lists shares created by the current user
// @Summary List my shares
// @Description List share links created by the current user
// @Tags shares
// @Produce json
// @Param page query int false "Page number"
// @Param page_size query int false "Page size"
// @Success 200 {object} Response
// @Router /api/v1/shares [get]
func (h *ShareHandler) ListByCreator(c *fiber.Ctx) error {
	userID, err := uuid.Parse(c.Get("X-User-ID"))
	if err != nil {
		return BadRequestResponse(c, "Invalid user ID")
	}

	page := c.QueryInt("page", 1)
	pageSize := c.QueryInt("page_size", 20)

	result, err := h.shareService.ListByCreator(c.Context(), userID, page, pageSize)
	if err != nil {
		return InternalServerErrorResponse(c, err.Error())
	}

	return SuccessResponse(c, result)
}

// AccessShare accesses a shared file (public endpoint)
// @Summary Access shared file
// @Description Get information about a shared file
// @Tags public
// @Produce json
// @Param token path string true "Share token"
// @Success 200 {object} Response
// @Failure 404 {object} Response
// @Router /share/{token} [get]
func (h *ShareHandler) AccessShare(c *fiber.Ctx) error {
	token := c.Params("token")

	share, err := h.shareService.GetByToken(c.Context(), token)
	if err != nil {
		return NotFoundResponse(c, "Share not found or expired")
	}

	// Don't include full URL in public response
	return SuccessResponse(c, fiber.Map{
		"file_name":     share.FileName,
		"has_password":  share.HasPassword,
		"allow_preview": share.AllowPreview,
		"expires_at":    share.ExpiresAt,
	})
}

// DownloadShared downloads a shared file (public endpoint)
// @Summary Download shared file
// @Description Download a file through a share link
// @Tags public
// @Produce octet-stream
// @Param token path string true "Share token"
// @Param password query string false "Share password"
// @Success 200 {file} binary
// @Failure 401 {object} Response
// @Failure 404 {object} Response
// @Router /share/{token}/download [get]
func (h *ShareHandler) DownloadShared(c *fiber.Ctx) error {
	token := c.Params("token")
	password := c.Query("password")

	share, err := h.shareService.Download(c.Context(), token, password)
	if err != nil {
		if err.Error() == "password required" || err.Error() == "invalid password" {
			return UnauthorizedResponse(c, err.Error())
		}
		return NotFoundResponse(c, err.Error())
	}

	// Get the file (use share's tenant for access check via file service)
	file, err := h.fileService.GetByID(c.Context(), share.FileID)
	if err != nil {
		return NotFoundResponse(c, "File not found")
	}

	reader, fileResult, err := h.fileService.Download(c.Context(), share.FileID, file.TenantID)
	if err != nil {
		return NotFoundResponse(c, "File not found")
	}
	defer reader.Close()

	c.Set("Content-Type", fileResult.MimeType)
	c.Set("Content-Disposition", "attachment; filename=\""+fileResult.Name+"\"")
	c.Set("Content-Length", strconv.FormatInt(fileResult.Size, 10))

	data, _ := io.ReadAll(reader)
	return c.Send(data)
}
