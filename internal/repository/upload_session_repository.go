package repository

import (
	"context"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/minisource/storage/internal/models"
	"gorm.io/gorm"
)

// UploadSessionRepository handles upload session database operations
type UploadSessionRepository struct {
	db *gorm.DB
}

// NewUploadSessionRepository creates a new UploadSessionRepository
func NewUploadSessionRepository(db *gorm.DB) *UploadSessionRepository {
	return &UploadSessionRepository{db: db}
}

// Create creates a new upload session
func (r *UploadSessionRepository) Create(ctx context.Context, session *models.UploadSession, chunkSize int64, sessionTTL time.Duration) error {
	session.ChunkSize = chunkSize
	session.TotalChunks = int(math.Ceil(float64(session.TotalSize) / float64(chunkSize)))
	session.UploadedChunks = models.IntArray{}
	session.Status = "pending"
	session.ExpiresAt = time.Now().Add(sessionTTL)

	return r.db.WithContext(ctx).Create(session).Error
}

// GetByID retrieves a session by ID
func (r *UploadSessionRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.UploadSession, error) {
	var session models.UploadSession
	err := r.db.WithContext(ctx).First(&session, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &session, nil
}

// GetByIDAndTenant retrieves a session by ID and tenant
func (r *UploadSessionRepository) GetByIDAndTenant(ctx context.Context, id, tenantID uuid.UUID) (*models.UploadSession, error) {
	var session models.UploadSession
	err := r.db.WithContext(ctx).First(&session, "id = ? AND tenant_id = ?", id, tenantID).Error
	if err != nil {
		return nil, err
	}
	return &session, nil
}

// Update updates a session
func (r *UploadSessionRepository) Update(ctx context.Context, session *models.UploadSession) error {
	return r.db.WithContext(ctx).Save(session).Error
}

// AddChunk marks a chunk as uploaded
func (r *UploadSessionRepository) AddChunk(ctx context.Context, id uuid.UUID, chunkIndex int, chunkSize int64) error {
	session, err := r.GetByID(ctx, id)
	if err != nil {
		return err
	}

	// Check if chunk already uploaded
	if session.UploadedChunks.Contains(chunkIndex) {
		return nil
	}

	session.UploadedChunks = append(session.UploadedChunks, chunkIndex)
	session.UploadedSize += chunkSize
	session.Status = "uploading"

	// Check if all chunks uploaded
	if len(session.UploadedChunks) >= session.TotalChunks {
		session.Status = "completed"
		now := time.Now()
		session.CompletedAt = &now
	}

	return r.Update(ctx, session)
}

// Delete deletes a session
func (r *UploadSessionRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&models.UploadSession{}, "id = ?", id).Error
}

// GetExpired retrieves expired sessions
func (r *UploadSessionRepository) GetExpired(ctx context.Context) ([]models.UploadSession, error) {
	var sessions []models.UploadSession
	err := r.db.WithContext(ctx).
		Where("expires_at < ? AND status != 'completed'", time.Now()).
		Find(&sessions).Error
	return sessions, err
}

// CleanupExpired deletes expired sessions
func (r *UploadSessionRepository) CleanupExpired(ctx context.Context) (int64, error) {
	result := r.db.WithContext(ctx).
		Where("expires_at < ? AND status != 'completed'", time.Now()).
		Delete(&models.UploadSession{})
	return result.RowsAffected, result.Error
}

// GetProgress calculates upload progress
func (r *UploadSessionRepository) GetProgress(session *models.UploadSession) float64 {
	if session.TotalSize == 0 {
		return 0
	}
	return float64(session.UploadedSize) / float64(session.TotalSize) * 100
}

// ListByUploader retrieves sessions by uploader
func (r *UploadSessionRepository) ListByUploader(ctx context.Context, uploadedBy uuid.UUID, status string) ([]models.UploadSession, error) {
	var sessions []models.UploadSession
	query := r.db.WithContext(ctx).Where("uploaded_by = ?", uploadedBy)
	if status != "" {
		query = query.Where("status = ?", status)
	}
	err := query.Order("created_at DESC").Find(&sessions).Error
	return sessions, err
}
