package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/minisource/storage/internal/models"
	"gorm.io/gorm"
)

// ThumbnailRepository handles thumbnail database operations
type ThumbnailRepository struct {
	db *gorm.DB
}

// NewThumbnailRepository creates a new ThumbnailRepository
func NewThumbnailRepository(db *gorm.DB) *ThumbnailRepository {
	return &ThumbnailRepository{db: db}
}

// Create creates a new thumbnail
func (r *ThumbnailRepository) Create(ctx context.Context, thumbnail *models.Thumbnail) error {
	return r.db.WithContext(ctx).Create(thumbnail).Error
}

// GetByID retrieves a thumbnail by ID
func (r *ThumbnailRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Thumbnail, error) {
	var thumbnail models.Thumbnail
	err := r.db.WithContext(ctx).First(&thumbnail, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &thumbnail, nil
}

// GetByFile retrieves thumbnails for a file
func (r *ThumbnailRepository) GetByFile(ctx context.Context, fileID uuid.UUID) ([]models.Thumbnail, error) {
	var thumbnails []models.Thumbnail
	err := r.db.WithContext(ctx).
		Where("file_id = ?", fileID).
		Order("width ASC").
		Find(&thumbnails).Error
	return thumbnails, err
}

// GetByFileAndSize retrieves a specific thumbnail size for a file
func (r *ThumbnailRepository) GetByFileAndSize(ctx context.Context, fileID uuid.UUID, width, height int) (*models.Thumbnail, error) {
	var thumbnail models.Thumbnail
	err := r.db.WithContext(ctx).
		First(&thumbnail, "file_id = ? AND width = ? AND height = ?", fileID, width, height).Error
	if err != nil {
		return nil, err
	}
	return &thumbnail, nil
}

// Delete deletes a thumbnail
func (r *ThumbnailRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&models.Thumbnail{}, "id = ?", id).Error
}

// DeleteByFile deletes all thumbnails for a file
func (r *ThumbnailRepository) DeleteByFile(ctx context.Context, fileID uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&models.Thumbnail{}, "file_id = ?", fileID).Error
}

// Exists checks if a thumbnail exists
func (r *ThumbnailRepository) Exists(ctx context.Context, fileID uuid.UUID, width, height int) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.Thumbnail{}).
		Where("file_id = ? AND width = ? AND height = ?", fileID, width, height).
		Count(&count).Error
	return count > 0, err
}
