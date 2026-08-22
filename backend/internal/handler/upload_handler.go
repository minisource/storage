package handler

import (
	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/minisource/storage/internal/models"
	"github.com/minisource/storage/internal/service"
)

// UploadHandler handles chunked upload HTTP requests
type UploadHandler struct {
	uploadService *service.UploadSessionService
	fileService   *service.FileService
}

// NewUploadHandler creates a new UploadHandler
func NewUploadHandler(uploadService *service.UploadSessionService, fileService *service.FileService) *UploadHandler {
	return &UploadHandler{
		uploadService: uploadService,
		fileService:   fileService,
	}
}

// CreateSession creates a new upload session
// @Summary Create upload session
// @Description Create a new chunked upload session
// @Tags uploads
// @Accept json
// @Produce json
// @Param request body models.CreateUploadSessionRequest true "Create request"
// @Success 201 {object} Response
// @Failure 400 {object} Response
// @Router /api/v1/uploads [post]
func (h *UploadHandler) CreateSession(c *fiber.Ctx) error {
	tenantID, err := uuid.Parse(c.Get("X-Tenant-ID"))
	if err != nil {
		return BadRequestResponse(c, "Invalid tenant ID")
	}

	userID, err := uuid.Parse(c.Get("X-User-ID"))
	if err != nil {
		return BadRequestResponse(c, "Invalid user ID")
	}

	var req models.CreateUploadSessionRequest
	if err := c.BodyParser(&req); err != nil {
		return BadRequestResponse(c, "Invalid request body")
	}

	req.TenantID = tenantID
	req.UploadedBy = userID

	if req.FileName == "" {
		return BadRequestResponse(c, "File name is required")
	}

	if req.TotalSize <= 0 {
		return BadRequestResponse(c, "Total size must be greater than 0")
	}

	session, err := h.uploadService.Create(c.Context(), req)
	if err != nil {
		return InternalServerErrorResponse(c, err.Error())
	}

	return CreatedResponse(c, session)
}

// GetSession retrieves an upload session
// @Summary Get upload session
// @Description Get upload session status
// @Tags uploads
// @Produce json
// @Param id path string true "Session ID"
// @Success 200 {object} Response
// @Failure 404 {object} Response
// @Router /api/v1/uploads/{id} [get]
func (h *UploadHandler) GetSession(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return BadRequestResponse(c, "Invalid session ID")
	}

	tenantID, err := uuid.Parse(c.Get("X-Tenant-ID"))
	if err != nil {
		return BadRequestResponse(c, "Invalid tenant ID")
	}

	userID, err := uuid.Parse(c.Get("X-User-ID"))
	if err != nil {
		return BadRequestResponse(c, "Invalid user ID")
	}

	session, err := h.uploadService.GetByIDAndTenant(c.Context(), id, tenantID)
	if err != nil {
		return NotFoundResponse(c, "Upload session not found")
	}

	// IDOR guard: only the uploader may read their own session.
	if session.UploadedBy == nil || *session.UploadedBy != userID {
		return ForbiddenResponse(c, "Access denied")
	}

	return SuccessResponse(c, session)
}

// UploadChunk uploads a chunk
// @Summary Upload chunk
// @Description Upload a file chunk
// @Tags uploads
// @Accept multipart/form-data
// @Produce json
// @Param id path string true "Session ID"
// @Param chunk_index formData int true "Chunk index"
// @Param chunk formData file true "Chunk data"
// @Success 200 {object} Response
// @Failure 400 {object} Response
// @Failure 404 {object} Response
// @Router /api/v1/uploads/{id}/chunks [post]
func (h *UploadHandler) UploadChunk(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return BadRequestResponse(c, "Invalid session ID")
	}

	chunkIndex := c.FormValue("chunk_index")
	if chunkIndex == "" {
		return BadRequestResponse(c, "Chunk index is required")
	}

	var chunkIndexInt int
	if _, err := fmt.Sscanf(chunkIndex, "%d", &chunkIndexInt); err != nil {
		return BadRequestResponse(c, "Invalid chunk index")
	}

	chunk, err := c.FormFile("chunk")
	if err != nil {
		return BadRequestResponse(c, "No chunk data provided")
	}

	tenantID, err := uuid.Parse(c.Get("X-Tenant-ID"))
	if err != nil {
		return BadRequestResponse(c, "Invalid tenant ID")
	}

	userID, err := uuid.Parse(c.Get("X-User-ID"))
	if err != nil {
		return BadRequestResponse(c, "Invalid user ID")
	}

	// Verify session exists AND belongs to the caller (IDOR guard)
	session, err := h.uploadService.GetSession(c.Context(), id)
	if err != nil {
		return NotFoundResponse(c, "Upload session not found")
	}
	if session.TenantID != tenantID || session.UploadedBy != userID {
		return ForbiddenResponse(c, "Access denied")
	}

	// Check if chunk already uploaded
	for _, uploaded := range session.UploadedChunks {
		if uploaded == chunkIndexInt {
			return SuccessMessageResponse(c, "Chunk already uploaded", nil)
		}
	}

	// Save chunk to temp storage
	// In a real implementation, you'd save to temp storage and track it
	// For now, we just track the chunk as uploaded

	result, err := h.uploadService.AddChunk(c.Context(), id, chunkIndexInt, chunk.Size)
	if err != nil {
		return InternalServerErrorResponse(c, err.Error())
	}

	return SuccessResponse(c, result)
}

// CompleteUpload completes a chunked upload
// @Summary Complete upload
// @Description Complete a chunked upload and create the file
// @Tags uploads
// @Produce json
// @Param id path string true "Session ID"
// @Success 201 {object} Response
// @Failure 400 {object} Response
// @Failure 404 {object} Response
// @Router /api/v1/uploads/{id}/complete [post]
func (h *UploadHandler) CompleteUpload(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return BadRequestResponse(c, "Invalid session ID")
	}

	tenantID, err := uuid.Parse(c.Get("X-Tenant-ID"))
	if err != nil {
		return BadRequestResponse(c, "Invalid tenant ID")
	}

	userID, err := uuid.Parse(c.Get("X-User-ID"))
	if err != nil {
		return BadRequestResponse(c, "Invalid user ID")
	}

	session, err := h.uploadService.GetSession(c.Context(), id)
	if err != nil {
		return NotFoundResponse(c, "Upload session not found")
	}
	if session.TenantID != tenantID || session.UploadedBy != userID {
		return ForbiddenResponse(c, "Access denied")
	}

	// Verify all chunks uploaded
	if len(session.UploadedChunks) < session.TotalChunks {
		return BadRequestResponse(c, "Not all chunks have been uploaded")
	}

	// Mark session as completed
	if err := h.uploadService.MarkCompleted(c.Context(), id); err != nil {
		return InternalServerErrorResponse(c, err.Error())
	}

	// In a real implementation, you would:
	// 1. Assemble chunks into final file
	// 2. Upload to storage provider
	// 3. Create file record
	// 4. Clean up temp files

	return SuccessMessageResponse(c, "Upload completed", fiber.Map{
		"session_id": id,
		"status":     "completed",
	})
}

// CancelUpload cancels an upload session
// @Summary Cancel upload
// @Description Cancel an upload session and clean up
// @Tags uploads
// @Param id path string true "Session ID"
// @Success 204
// @Failure 404 {object} Response
// @Router /api/v1/uploads/{id} [delete]
func (h *UploadHandler) CancelUpload(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return BadRequestResponse(c, "Invalid session ID")
	}

	tenantID, err := uuid.Parse(c.Get("X-Tenant-ID"))
	if err != nil {
		return BadRequestResponse(c, "Invalid tenant ID")
	}

	userID, err := uuid.Parse(c.Get("X-User-ID"))
	if err != nil {
		return BadRequestResponse(c, "Invalid user ID")
	}

	// IDOR guard: only the uploader may cancel their own session.
	session, err := h.uploadService.GetSession(c.Context(), id)
	if err != nil {
		return NotFoundResponse(c, "Upload session not found")
	}
	if session.TenantID != tenantID || session.UploadedBy != userID {
		return ForbiddenResponse(c, "Access denied")
	}

	if err := h.uploadService.Delete(c.Context(), id); err != nil {
		return InternalServerErrorResponse(c, err.Error())
	}

	return NoContentResponse(c)
}

// ListSessions lists upload sessions for the current user
// @Summary List upload sessions
// @Description List upload sessions for the current user
// @Tags uploads
// @Produce json
// @Param status query string false "Filter by status"
// @Success 200 {object} Response
// @Router /api/v1/uploads [get]
func (h *UploadHandler) ListSessions(c *fiber.Ctx) error {
	userID, err := uuid.Parse(c.Get("X-User-ID"))
	if err != nil {
		return BadRequestResponse(c, "Invalid user ID")
	}

	status := c.Query("status")

	sessions, err := h.uploadService.ListByUploader(c.Context(), userID, status)
	if err != nil {
		return InternalServerErrorResponse(c, err.Error())
	}

	return SuccessResponse(c, sessions)
}
