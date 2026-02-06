package repository

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"time"

	"github.com/google/uuid"
	"github.com/minisource/storage/internal/models"
	"gorm.io/gorm"
)

// ShareRepository handles file share database operations
type ShareRepository struct {
	db *gorm.DB
}

// NewShareRepository creates a new ShareRepository
func NewShareRepository(db *gorm.DB) *ShareRepository {
	return &ShareRepository{db: db}
}

// Create creates a new file share
func (r *ShareRepository) Create(ctx context.Context, share *models.FileShare) error {
	// Generate unique token
	token, err := generateToken(32)
	if err != nil {
		return err
	}
	share.Token = token

	return r.db.WithContext(ctx).Create(share).Error
}

// GetByID retrieves a share by ID
func (r *ShareRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.FileShare, error) {
	var share models.FileShare
	err := r.db.WithContext(ctx).
		Preload("File").
		First(&share, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &share, nil
}

// GetByToken retrieves a share by token
func (r *ShareRepository) GetByToken(ctx context.Context, token string) (*models.FileShare, error) {
	var share models.FileShare
	err := r.db.WithContext(ctx).
		Preload("File").
		First(&share, "token = ? AND is_active = true", token).Error
	if err != nil {
		return nil, err
	}
	return &share, nil
}

// GetByFile retrieves all shares for a file
func (r *ShareRepository) GetByFile(ctx context.Context, fileID uuid.UUID) ([]models.FileShare, error) {
	var shares []models.FileShare
	err := r.db.WithContext(ctx).
		Where("file_id = ?", fileID).
		Order("created_at DESC").
		Find(&shares).Error
	return shares, err
}

// Update updates a share
func (r *ShareRepository) Update(ctx context.Context, share *models.FileShare) error {
	return r.db.WithContext(ctx).Save(share).Error
}

// Delete soft deletes a share
func (r *ShareRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&models.FileShare{}, "id = ?", id).Error
}

// Deactivate deactivates a share
func (r *ShareRepository) Deactivate(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).
		Model(&models.FileShare{}).
		Where("id = ?", id).
		Update("is_active", false).Error
}

// IncrementDownloads increments the download counter
func (r *ShareRepository) IncrementDownloads(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).
		Model(&models.FileShare{}).
		Where("id = ?", id).
		UpdateColumn("downloads", gorm.Expr("downloads + 1")).
		Error
}

// IsValid checks if a share is valid for access
func (r *ShareRepository) IsValid(ctx context.Context, token string) (*models.FileShare, bool, string) {
	share, err := r.GetByToken(ctx, token)
	if err != nil {
		return nil, false, "share not found"
	}

	if !share.IsActive {
		return share, false, "share is inactive"
	}

	if share.ExpiresAt != nil && time.Now().After(*share.ExpiresAt) {
		return share, false, "share has expired"
	}

	if share.MaxDownloads != nil && share.Downloads >= *share.MaxDownloads {
		return share, false, "download limit reached"
	}

	return share, true, ""
}

// ListByCreator retrieves shares created by a user
func (r *ShareRepository) ListByCreator(ctx context.Context, createdBy uuid.UUID, page, pageSize int) ([]models.FileShare, int64, error) {
	var shares []models.FileShare
	var total int64

	query := r.db.WithContext(ctx).Model(&models.FileShare{}).
		Where("created_by = ?", createdBy)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if offset < 0 {
		offset = 0
	}

	err := query.
		Preload("File").
		Order("created_at DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&shares).Error

	return shares, total, err
}

// CleanupExpired removes expired shares
func (r *ShareRepository) CleanupExpired(ctx context.Context) (int64, error) {
	result := r.db.WithContext(ctx).
		Where("expires_at IS NOT NULL AND expires_at < ?", time.Now()).
		Delete(&models.FileShare{})
	return result.RowsAffected, result.Error
}

// generateToken generates a cryptographically secure random token
func generateToken(length int) (string, error) {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}
