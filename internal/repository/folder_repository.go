package repository

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/minisource/storage/internal/models"
	"gorm.io/gorm"
)

// FolderRepository handles folder database operations
type FolderRepository struct {
	db *gorm.DB
}

// NewFolderRepository creates a new FolderRepository
func NewFolderRepository(db *gorm.DB) *FolderRepository {
	return &FolderRepository{db: db}
}

// Create creates a new folder
func (r *FolderRepository) Create(ctx context.Context, folder *models.Folder) error {
	// Build the path
	if folder.ParentID != nil {
		parent, err := r.GetByID(ctx, *folder.ParentID)
		if err != nil {
			return fmt.Errorf("parent folder not found: %w", err)
		}
		folder.Path = parent.Path + "/" + folder.Name
	} else {
		folder.Path = "/" + folder.Name
	}

	return r.db.WithContext(ctx).Create(folder).Error
}

// GetByID retrieves a folder by ID
func (r *FolderRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Folder, error) {
	var folder models.Folder
	err := r.db.WithContext(ctx).First(&folder, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &folder, nil
}

// GetByIDAndTenant retrieves a folder by ID and tenant
func (r *FolderRepository) GetByIDAndTenant(ctx context.Context, id, tenantID uuid.UUID) (*models.Folder, error) {
	var folder models.Folder
	err := r.db.WithContext(ctx).First(&folder, "id = ? AND tenant_id = ?", id, tenantID).Error
	if err != nil {
		return nil, err
	}
	return &folder, nil
}

// GetByPath retrieves a folder by path and tenant
func (r *FolderRepository) GetByPath(ctx context.Context, path string, tenantID uuid.UUID) (*models.Folder, error) {
	var folder models.Folder
	err := r.db.WithContext(ctx).First(&folder, "path = ? AND tenant_id = ?", path, tenantID).Error
	if err != nil {
		return nil, err
	}
	return &folder, nil
}

// Update updates a folder
func (r *FolderRepository) Update(ctx context.Context, folder *models.Folder) error {
	// If name changed, update path and children paths
	var oldFolder models.Folder
	if err := r.db.WithContext(ctx).First(&oldFolder, "id = ?", folder.ID).Error; err != nil {
		return err
	}

	oldPath := oldFolder.Path
	newPath := folder.Path

	if folder.Name != oldFolder.Name || folder.ParentID != oldFolder.ParentID {
		// Rebuild path
		if folder.ParentID != nil {
			parent, err := r.GetByID(ctx, *folder.ParentID)
			if err != nil {
				return err
			}
			newPath = parent.Path + "/" + folder.Name
		} else {
			newPath = "/" + folder.Name
		}
		folder.Path = newPath

		// Update children paths
		if oldPath != newPath {
			err := r.db.WithContext(ctx).
				Model(&models.Folder{}).
				Where("path LIKE ?", oldPath+"/%").
				UpdateColumn("path", gorm.Expr("REPLACE(path, ?, ?)", oldPath, newPath)).
				Error
			if err != nil {
				return err
			}

			// Update file paths
			err = r.db.WithContext(ctx).
				Model(&models.File{}).
				Where("path LIKE ?", oldPath+"/%").
				UpdateColumn("path", gorm.Expr("REPLACE(path, ?, ?)", oldPath, newPath)).
				Error
			if err != nil {
				return err
			}
		}
	}

	return r.db.WithContext(ctx).Save(folder).Error
}

// Delete soft deletes a folder and its contents
func (r *FolderRepository) Delete(ctx context.Context, id uuid.UUID) error {
	folder, err := r.GetByID(ctx, id)
	if err != nil {
		return err
	}

	// Delete all files in this folder and subfolders
	if err := r.db.WithContext(ctx).
		Where("path LIKE ?", folder.Path+"/%").
		Delete(&models.File{}).Error; err != nil {
		return err
	}

	// Delete files directly in this folder
	if err := r.db.WithContext(ctx).
		Where("folder_id = ?", id).
		Delete(&models.File{}).Error; err != nil {
		return err
	}

	// Delete all subfolders
	if err := r.db.WithContext(ctx).
		Where("path LIKE ?", folder.Path+"/%").
		Delete(&models.Folder{}).Error; err != nil {
		return err
	}

	// Delete the folder itself
	return r.db.WithContext(ctx).Delete(&models.Folder{}, "id = ?", id).Error
}

// List retrieves folders with filters
func (r *FolderRepository) List(ctx context.Context, filter models.FolderFilter) ([]models.Folder, int64, error) {
	var folders []models.Folder
	var total int64

	query := r.db.WithContext(ctx).Model(&models.Folder{})
	query = r.applyFilters(query, filter)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	query = r.applySorting(query, filter)

	if filter.PageSize > 0 {
		offset := (filter.Page - 1) * filter.PageSize
		if offset < 0 {
			offset = 0
		}
		query = query.Offset(offset).Limit(filter.PageSize)
	}

	err := query.Find(&folders).Error
	return folders, total, err
}

// ListByParent retrieves folders by parent ID
func (r *FolderRepository) ListByParent(ctx context.Context, parentID *uuid.UUID, tenantID uuid.UUID) ([]models.Folder, error) {
	var folders []models.Folder
	query := r.db.WithContext(ctx).Where("tenant_id = ?", tenantID)
	if parentID != nil {
		query = query.Where("parent_id = ?", *parentID)
	} else {
		query = query.Where("parent_id IS NULL")
	}
	err := query.Order("name ASC").Find(&folders).Error
	return folders, err
}

// GetTree retrieves the folder tree starting from a parent
func (r *FolderRepository) GetTree(ctx context.Context, parentID *uuid.UUID, tenantID uuid.UUID, depth int) ([]models.FolderTreeResponse, error) {
	folders, err := r.ListByParent(ctx, parentID, tenantID)
	if err != nil {
		return nil, err
	}

	result := make([]models.FolderTreeResponse, len(folders))
	for i, folder := range folders {
		stats, err := r.GetFolderStats(ctx, folder.ID)
		if err != nil {
			return nil, err
		}

		result[i] = models.FolderTreeResponse{
			FolderResponse: models.FolderResponse{
				ID:          folder.ID,
				TenantID:    folder.TenantID,
				ParentID:    folder.ParentID,
				Name:        folder.Name,
				Path:        folder.Path,
				Description: folder.Description,
				IsPublic:    folder.IsPublic,
				Metadata:    folder.Metadata,
				FileCount:   stats.FileCount,
				FolderCount: stats.FolderCount,
				TotalSize:   stats.TotalSize,
				CreatedBy:   folder.CreatedBy,
				CreatedAt:   folder.CreatedAt,
				UpdatedAt:   folder.UpdatedAt,
			},
		}

		if depth > 1 || depth < 0 {
			children, err := r.GetTree(ctx, &folder.ID, tenantID, depth-1)
			if err != nil {
				return nil, err
			}
			result[i].Children = children
		}
	}

	return result, nil
}

// GetBreadcrumb retrieves the breadcrumb path for a folder
func (r *FolderRepository) GetBreadcrumb(ctx context.Context, id uuid.UUID) ([]models.Folder, error) {
	folder, err := r.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	var breadcrumb []models.Folder
	pathParts := strings.Split(strings.Trim(folder.Path, "/"), "/")

	currentPath := ""
	for _, part := range pathParts {
		if part == "" {
			continue
		}
		currentPath += "/" + part
		var f models.Folder
		if err := r.db.WithContext(ctx).First(&f, "path = ? AND tenant_id = ?", currentPath, folder.TenantID).Error; err != nil {
			continue
		}
		breadcrumb = append(breadcrumb, f)
	}

	return breadcrumb, nil
}

// FolderStats holds folder statistics
type FolderStats struct {
	FileCount   int64
	FolderCount int64
	TotalSize   int64
}

// GetFolderStats retrieves statistics for a folder
func (r *FolderRepository) GetFolderStats(ctx context.Context, folderID uuid.UUID) (*FolderStats, error) {
	folder, err := r.GetByID(ctx, folderID)
	if err != nil {
		return nil, err
	}

	var stats FolderStats

	// Count files in this folder and subfolders
	if err := r.db.WithContext(ctx).
		Model(&models.File{}).
		Where("folder_id = ? OR path LIKE ?", folderID, folder.Path+"/%").
		Select("COUNT(*) as file_count, COALESCE(SUM(size), 0) as total_size").
		Scan(&stats).Error; err != nil {
		return nil, err
	}

	// Count subfolders
	var folderCount int64
	if err := r.db.WithContext(ctx).
		Model(&models.Folder{}).
		Where("path LIKE ?", folder.Path+"/%").
		Count(&folderCount).Error; err != nil {
		return nil, err
	}
	stats.FolderCount = folderCount

	return &stats, nil
}

// Exists checks if a folder with the same name exists in the same parent
func (r *FolderRepository) Exists(ctx context.Context, name string, parentID *uuid.UUID, tenantID uuid.UUID) (bool, error) {
	var count int64
	query := r.db.WithContext(ctx).Model(&models.Folder{}).
		Where("name = ? AND tenant_id = ?", name, tenantID)
	if parentID != nil {
		query = query.Where("parent_id = ?", *parentID)
	} else {
		query = query.Where("parent_id IS NULL")
	}
	err := query.Count(&count).Error
	return count > 0, err
}

func (r *FolderRepository) applyFilters(query *gorm.DB, filter models.FolderFilter) *gorm.DB {
	query = query.Where("tenant_id = ?", filter.TenantID)

	if filter.ParentID != nil {
		query = query.Where("parent_id = ?", *filter.ParentID)
	}

	if filter.Name != "" {
		query = query.Where("name ILIKE ?", "%"+filter.Name+"%")
	}

	if filter.IsPublic != nil {
		query = query.Where("is_public = ?", *filter.IsPublic)
	}

	if filter.CreatedBy != nil {
		query = query.Where("created_by = ?", *filter.CreatedBy)
	}

	return query
}

func (r *FolderRepository) applySorting(query *gorm.DB, filter models.FolderFilter) *gorm.DB {
	sortBy := filter.SortBy
	if sortBy == "" {
		sortBy = "name"
	}

	sortOrder := "ASC"
	if filter.SortOrder == "desc" {
		sortOrder = "DESC"
	}

	allowedSortFields := map[string]bool{
		"name":       true,
		"created_at": true,
		"updated_at": true,
	}

	if allowedSortFields[sortBy] {
		query = query.Order(sortBy + " " + sortOrder)
	} else {
		query = query.Order("name ASC")
	}

	return query
}
