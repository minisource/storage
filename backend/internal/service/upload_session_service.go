package service

import (
	"context"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/minisource/storage/config"
	"github.com/minisource/storage/internal/models"
	"github.com/minisource/storage/internal/repository"
)

// UploadSessionService handles upload session business logic
type UploadSessionService struct {
	sessionRepo *repository.UploadSessionRepository
	config      *config.Config
}

// NewUploadSessionService creates a new UploadSessionService
func NewUploadSessionService(
	sessionRepo *repository.UploadSessionRepository,
	cfg *config.Config,
) *UploadSessionService {
	return &UploadSessionService{
		sessionRepo: sessionRepo,
		config:      cfg,
	}
}

// Create creates a new upload session
func (s *UploadSessionService) Create(ctx context.Context, req models.CreateUploadSessionRequest) (*models.UploadSessionResponse, error) {
	session := &models.UploadSession{
		TenantID:   req.TenantID,
		FolderID:   req.FolderID,
		FileName:   req.FileName,
		MimeType:   req.MimeType,
		TotalSize:  req.TotalSize,
		Hash:       req.Hash,
		UploadedBy: req.UploadedBy,
	}

	if err := s.sessionRepo.Create(ctx, session, s.config.Upload.ChunkSize, s.config.Upload.SessionTTL); err != nil {
		return nil, err
	}

	return s.toSessionResponse(session), nil
}

// GetByID retrieves a session by ID
func (s *UploadSessionService) GetByID(ctx context.Context, id uuid.UUID) (*models.UploadSessionResponse, error) {
	session, err := s.sessionRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return s.toSessionResponse(session), nil
}

// GetByIDAndTenant retrieves a session by ID and tenant
func (s *UploadSessionService) GetByIDAndTenant(ctx context.Context, id, tenantID uuid.UUID) (*models.UploadSessionResponse, error) {
	session, err := s.sessionRepo.GetByIDAndTenant(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}
	return s.toSessionResponse(session), nil
}

// AddChunk marks a chunk as uploaded
func (s *UploadSessionService) AddChunk(ctx context.Context, id uuid.UUID, chunkIndex int, chunkSize int64) (*models.UploadSessionResponse, error) {
	if err := s.sessionRepo.AddChunk(ctx, id, chunkIndex, chunkSize); err != nil {
		return nil, err
	}

	session, err := s.sessionRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return s.toSessionResponse(session), nil
}

// GetSession returns the raw session for further processing
func (s *UploadSessionService) GetSession(ctx context.Context, id uuid.UUID) (*models.UploadSession, error) {
	return s.sessionRepo.GetByID(ctx, id)
}

// MarkCompleted marks a session as completed
func (s *UploadSessionService) MarkCompleted(ctx context.Context, id uuid.UUID) error {
	session, err := s.sessionRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	session.Status = "completed"
	now := time.Now()
	session.CompletedAt = &now

	return s.sessionRepo.Update(ctx, session)
}

// MarkFailed marks a session as failed
func (s *UploadSessionService) MarkFailed(ctx context.Context, id uuid.UUID) error {
	session, err := s.sessionRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	session.Status = "failed"
	return s.sessionRepo.Update(ctx, session)
}

// Delete deletes a session
func (s *UploadSessionService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.sessionRepo.Delete(ctx, id)
}

// ListByUploader lists sessions by uploader
func (s *UploadSessionService) ListByUploader(ctx context.Context, uploadedBy uuid.UUID, status string) ([]models.UploadSessionResponse, error) {
	sessions, err := s.sessionRepo.ListByUploader(ctx, uploadedBy, status)
	if err != nil {
		return nil, err
	}

	responses := make([]models.UploadSessionResponse, len(sessions))
	for i, session := range sessions {
		responses[i] = *s.toSessionResponse(&session)
	}

	return responses, nil
}

// CleanupExpired removes expired sessions
func (s *UploadSessionService) CleanupExpired(ctx context.Context) (int64, error) {
	return s.sessionRepo.CleanupExpired(ctx)
}

func (s *UploadSessionService) toSessionResponse(session *models.UploadSession) *models.UploadSessionResponse {
	progress := float64(0)
	if session.TotalSize > 0 {
		progress = math.Round(float64(session.UploadedSize)/float64(session.TotalSize)*10000) / 100
	}

	return &models.UploadSessionResponse{
		ID:             session.ID,
		TenantID:       session.TenantID,
		FolderID:       session.FolderID,
		FileName:       session.FileName,
		MimeType:       session.MimeType,
		TotalSize:      session.TotalSize,
		ChunkSize:      session.ChunkSize,
		TotalChunks:    session.TotalChunks,
		UploadedChunks: session.UploadedChunks,
		UploadedSize:   session.UploadedSize,
		Progress:       progress,
		Status:         session.Status,
		ExpiresAt:      session.ExpiresAt,
		CreatedAt:      session.CreatedAt,
		UploadedBy:     &session.UploadedBy,
	}
}
