package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/minisource/storage/internal/models"
	"gorm.io/gorm"
)

// FileRepository handles file database operations
type FileRepository struct {
	db *gorm.DB
}

// NewFileRepository creates a new FileRepository
func NewFileRepository(db *gorm.DB) *FileRepository {
	return &FileRepository{db: db}
}

// Create creates a new file
func (r *FileRepository) Create(ctx context.Context, file *models.File) error {
	return r.db.WithContext(ctx).Create(file).Error
}

// GetByID retrieves a file by ID
func (r *FileRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.File, error) {
	var file models.File
	err := r.db.WithContext(ctx).
		Preload("Folder").
		Preload("Thumbnails").
		First(&file, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &file, nil
}

// GetByIDAndTenant retrieves a file by ID and tenant
func (r *FileRepository) GetByIDAndTenant(ctx context.Context, id, tenantID uuid.UUID) (*models.File, error) {
	var file models.File
	err := r.db.WithContext(ctx).
		Preload("Folder").
		Preload("Thumbnails").
		First(&file, "id = ? AND tenant_id = ?", id, tenantID).Error
	if err != nil {
		return nil, err
	}
	return &file, nil
}

// GetByPath retrieves a file by path and tenant
func (r *FileRepository) GetByPath(ctx context.Context, path string, tenantID uuid.UUID) (*models.File, error) {
	var file models.File
	err := r.db.WithContext(ctx).
		Preload("Folder").
		First(&file, "path = ? AND tenant_id = ?", path, tenantID).Error
	if err != nil {
		return nil, err
	}
	return &file, nil
}

// GetByHash retrieves files by hash
func (r *FileRepository) GetByHash(ctx context.Context, hash string, tenantID uuid.UUID) ([]models.File, error) {
	var files []models.File
	err := r.db.WithContext(ctx).
		Where("hash = ? AND tenant_id = ?", hash, tenantID).
		Find(&files).Error
	return files, err
}

// Update updates a file
func (r *FileRepository) Update(ctx context.Context, file *models.File) error {
	return r.db.WithContext(ctx).Save(file).Error
}

// Delete soft deletes a file
func (r *FileRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&models.File{}, "id = ?", id).Error
}

// DeleteByIDAndTenant soft deletes a file scoped to a tenant
func (r *FileRepository) DeleteByIDAndTenant(ctx context.Context, id, tenantID uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&models.File{}, "id = ? AND tenant_id = ?", id, tenantID).Error
}

// HardDelete permanently deletes a file
func (r *FileRepository) HardDelete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Unscoped().Delete(&models.File{}, "id = ?", id).Error
}

// HardDeleteByIDAndTenant permanently deletes a file scoped to a tenant
func (r *FileRepository) HardDeleteByIDAndTenant(ctx context.Context, id, tenantID uuid.UUID) error {
	return r.db.WithContext(ctx).Unscoped().Delete(&models.File{}, "id = ? AND tenant_id = ?", id, tenantID).Error
}

// List retrieves files with filters
func (r *FileRepository) List(ctx context.Context, filter models.FileFilter) ([]models.File, int64, error) {
	var files []models.File
	var total int64

	query := r.db.WithContext(ctx).Model(&models.File{})
	query = r.applyFilters(query, filter)

	// Count total
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply sorting
	query = r.applySorting(query, filter)

	// Apply pagination
	if filter.PageSize > 0 {
		offset := (filter.Page - 1) * filter.PageSize
		if offset < 0 {
			offset = 0
		}
		query = query.Offset(offset).Limit(filter.PageSize)
	}

	err := query.Preload("Folder").Preload("Thumbnails").Find(&files).Error
	return files, total, err
}

// ListByFolder retrieves files in a folder
func (r *FileRepository) ListByFolder(ctx context.Context, folderID *uuid.UUID, tenantID uuid.UUID) ([]models.File, error) {
	var files []models.File
	query := r.db.WithContext(ctx).Where("tenant_id = ?", tenantID)
	if folderID != nil {
		query = query.Where("folder_id = ?", *folderID)
	} else {
		query = query.Where("folder_id IS NULL")
	}
	err := query.Preload("Thumbnails").Find(&files).Error
	return files, err
}

// GetVersions retrieves all versions of a file
func (r *FileRepository) GetVersions(ctx context.Context, parentFileID uuid.UUID) ([]models.File, error) {
	var files []models.File
	err := r.db.WithContext(ctx).
		Where("parent_file_id = ? OR id = ?", parentFileID, parentFileID).
		Order("version_number DESC").
		Find(&files).Error
	return files, err
}

// IncrementDownloads increments the download counter
func (r *FileRepository) IncrementDownloads(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).
		Model(&models.File{}).
		Where("id = ?", id).
		UpdateColumn("downloads", gorm.Expr("downloads + 1")).
		UpdateColumn("last_accessed_at", gorm.Expr("NOW()")).
		Error
}

// IncrementDownloadsByIDAndTenant increments the download counter scoped to a tenant
func (r *FileRepository) IncrementDownloadsByIDAndTenant(ctx context.Context, id, tenantID uuid.UUID) error {
	return r.db.WithContext(ctx).
		Model(&models.File{}).
		Where("id = ? AND tenant_id = ?", id, tenantID).
		UpdateColumn("downloads", gorm.Expr("downloads + 1")).
		UpdateColumn("last_accessed_at", gorm.Expr("NOW()")).
		Error
}

// GetSoftDeletedFiles retrieves soft-deleted files older than the given time (for async cleanup)
func (r *FileRepository) GetSoftDeletedFiles(ctx context.Context, olderThan time.Time, limit int) ([]models.File, error) {
	var files []models.File
	if limit <= 0 {
		limit = 100
	}
	err := r.db.WithContext(ctx).
		Unscoped().
		Where("deleted_at IS NOT NULL AND deleted_at < ?", olderThan).
		Order("deleted_at ASC").
		Limit(limit).
		Find(&files).Error
	return files, err
}

// GetStorageUsage calculates storage usage for a tenant
func (r *FileRepository) GetStorageUsage(ctx context.Context, tenantID uuid.UUID) (int64, int64, error) {
	var result struct {
		TotalSize int64
		FileCount int64
	}
	err := r.db.WithContext(ctx).
		Model(&models.File{}).
		Where("tenant_id = ?", tenantID).
		Select("COALESCE(SUM(size), 0) as total_size, COUNT(*) as file_count").
		Scan(&result).Error
	return result.TotalSize, result.FileCount, err
}

// GetExpiredFiles retrieves files that have expired
func (r *FileRepository) GetExpiredFiles(ctx context.Context) ([]models.File, error) {
	var files []models.File
	err := r.db.WithContext(ctx).
		Where("expires_at IS NOT NULL AND expires_at < NOW()").
		Find(&files).Error
	return files, err
}

func (r *FileRepository) applyFilters(query *gorm.DB, filter models.FileFilter) *gorm.DB {
	query = query.Where("tenant_id = ?", filter.TenantID)

	if filter.ApplicationCode != "" {
		query = query.Where("application_code = ?", filter.ApplicationCode)
	}

	if filter.FolderID != nil {
		query = query.Where("folder_id = ?", *filter.FolderID)
	}

	if filter.Name != "" {
		query = query.Where("name ILIKE ?", "%"+filter.Name+"%")
	}

	if filter.MimeType != "" {
		query = query.Where("mime_type LIKE ?", filter.MimeType+"%")
	}

	if filter.FileType != "" {
		switch filter.FileType {
		case "image":
			query = query.Where("mime_type LIKE 'image/%'")
		case "video":
			query = query.Where("mime_type LIKE 'video/%'")
		case "audio":
			query = query.Where("mime_type LIKE 'audio/%'")
		case "document":
			query = query.Where("mime_type LIKE 'application/pdf' OR mime_type LIKE '%document%' OR mime_type LIKE '%word%'")
		}
	}

	if filter.Category != "" {
		query = query.Where("category = ?", filter.Category)
	}

	if filter.EntityType != "" {
		query = query.Where("entity_type = ?", filter.EntityType)
	}

	if filter.EntityID != nil {
		query = query.Where("entity_id = ?", *filter.EntityID)
	}

	if filter.Visibility != nil {
		query = query.Where("visibility = ?", *filter.Visibility)
	}

	if filter.Status != nil {
		query = query.Where("status = ?", *filter.Status)
	} else {
		// By default, exclude deleted/soft-deleted files
		query = query.Where("status != ?", models.StatusDeleted)
	}

	if filter.OwnerUserID != nil {
		query = query.Where("owner_user_id = ?", *filter.OwnerUserID)
	}

	if len(filter.Tags) > 0 {
		query = query.Where("tags && ?", filter.Tags)
	}

	if filter.IsPublic != nil {
		query = query.Where("is_public = ?", *filter.IsPublic)
	}

	if filter.UploadedBy != nil {
		query = query.Where("uploaded_by = ?", *filter.UploadedBy)
	}

	if filter.MinSize != nil {
		query = query.Where("size >= ?", *filter.MinSize)
	}

	if filter.MaxSize != nil {
		query = query.Where("size <= ?", *filter.MaxSize)
	}

	if filter.FromDate != nil {
		query = query.Where("created_at >= ?", *filter.FromDate)
	}

	if filter.ToDate != nil {
		query = query.Where("created_at <= ?", *filter.ToDate)
	}

	// Only current versions by default
	query = query.Where("current_version = true")

	return query
}

func (r *FileRepository) applySorting(query *gorm.DB, filter models.FileFilter) *gorm.DB {
	sortBy := filter.SortBy
	if sortBy == "" {
		sortBy = "created_at"
	}

	sortOrder := "DESC"
	if filter.SortOrder == "asc" {
		sortOrder = "ASC"
	}

	allowedSortFields := map[string]bool{
		"name":       true,
		"size":       true,
		"created_at": true,
		"updated_at": true,
		"downloads":  true,
	}

	if allowedSortFields[sortBy] {
		query = query.Order(sortBy + " " + sortOrder)
	} else {
		query = query.Order("created_at DESC")
	}

	return query
}
