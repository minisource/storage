package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/minisource/storage/internal/models"
	"github.com/minisource/storage/internal/repository"
)

// FolderService handles folder business logic
type FolderService struct {
	folderRepo *repository.FolderRepository
	fileRepo   *repository.FileRepository
	usageRepo  *repository.StorageUsageRepository
}

// NewFolderService creates a new FolderService
func NewFolderService(
	folderRepo *repository.FolderRepository,
	fileRepo *repository.FileRepository,
	usageRepo *repository.StorageUsageRepository,
) *FolderService {
	return &FolderService{
		folderRepo: folderRepo,
		fileRepo:   fileRepo,
		usageRepo:  usageRepo,
	}
}

// Create creates a new folder
func (s *FolderService) Create(ctx context.Context, req models.CreateFolderRequest) (*models.Folder, error) {
	// Check if folder with same name exists in parent
	exists, err := s.folderRepo.Exists(ctx, req.Name, req.ParentID, req.TenantID)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, fmt.Errorf("folder with name '%s' already exists", req.Name)
	}

	folder := &models.Folder{
		TenantID:    req.TenantID,
		ParentID:    req.ParentID,
		Name:        req.Name,
		Description: req.Description,
		IsPublic:    req.IsPublic,
		Metadata:    req.Metadata,
		CreatedBy:   req.CreatedBy,
	}

	if err := s.folderRepo.Create(ctx, folder); err != nil {
		return nil, err
	}

	// Update folder count
	s.usageRepo.IncrementFolderCount(ctx, req.TenantID, 1)

	return folder, nil
}

// GetByID retrieves a folder by ID
func (s *FolderService) GetByID(ctx context.Context, id uuid.UUID) (*models.Folder, error) {
	return s.folderRepo.GetByID(ctx, id)
}

// GetByIDAndTenant retrieves a folder by ID and tenant
func (s *FolderService) GetByIDAndTenant(ctx context.Context, id, tenantID uuid.UUID) (*models.Folder, error) {
	return s.folderRepo.GetByIDAndTenant(ctx, id, tenantID)
}

// GetByPath retrieves a folder by path
func (s *FolderService) GetByPath(ctx context.Context, path string, tenantID uuid.UUID) (*models.Folder, error) {
	return s.folderRepo.GetByPath(ctx, path, tenantID)
}

// Update updates a folder
func (s *FolderService) Update(ctx context.Context, id, tenantID uuid.UUID, req models.UpdateFolderRequest) (*models.Folder, error) {
	folder, err := s.folderRepo.GetByIDAndTenant(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}

	if req.Name != nil && *req.Name != "" {
		// Check for name conflict
		exists, err := s.folderRepo.Exists(ctx, *req.Name, folder.ParentID, tenantID)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, fmt.Errorf("folder with name '%s' already exists", *req.Name)
		}
		folder.Name = *req.Name
	}

	if req.Description != nil {
		folder.Description = *req.Description
	}

	if req.ParentID != nil {
		// Prevent moving folder into itself or its children
		if *req.ParentID == id {
			return nil, fmt.Errorf("cannot move folder into itself")
		}
		folder.ParentID = req.ParentID
	}

	if req.IsPublic != nil {
		folder.IsPublic = *req.IsPublic
	}

	if req.Metadata != nil {
		folder.Metadata = req.Metadata
	}

	if err := s.folderRepo.Update(ctx, folder); err != nil {
		return nil, err
	}

	return folder, nil
}

// Delete deletes a folder and its contents
func (s *FolderService) Delete(ctx context.Context, id, tenantID uuid.UUID) error {
	folder, err := s.folderRepo.GetByIDAndTenant(ctx, id, tenantID)
	if err != nil {
		return err
	}

	// Get stats for usage update
	stats, _ := s.folderRepo.GetFolderStats(ctx, id)

	if err := s.folderRepo.Delete(ctx, id); err != nil {
		return err
	}

	// Update usage
	if stats != nil {
		s.usageRepo.DecrementUsage(ctx, tenantID, stats.TotalSize, stats.FileCount)
		s.usageRepo.DecrementFolderCount(ctx, tenantID, stats.FolderCount+1) // +1 for the folder itself
	} else {
		s.usageRepo.DecrementFolderCount(ctx, tenantID, 1)
	}

	_ = folder // suppress unused warning

	return nil
}

// List lists folders with filters
func (s *FolderService) List(ctx context.Context, filter models.FolderFilter) (*models.PaginatedResponse[models.FolderResponse], error) {
	folders, total, err := s.folderRepo.List(ctx, filter)
	if err != nil {
		return nil, err
	}

	responses := make([]models.FolderResponse, len(folders))
	for i, folder := range folders {
		responses[i] = s.toFolderResponse(ctx, &folder)
	}

	totalPages := int(total) / filter.PageSize
	if int(total)%filter.PageSize > 0 {
		totalPages++
	}

	return &models.PaginatedResponse[models.FolderResponse]{
		Data:       responses,
		Total:      total,
		Page:       filter.Page,
		PageSize:   filter.PageSize,
		TotalPages: totalPages,
	}, nil
}

// ListByParent lists folders by parent
func (s *FolderService) ListByParent(ctx context.Context, parentID *uuid.UUID, tenantID uuid.UUID) ([]models.FolderResponse, error) {
	folders, err := s.folderRepo.ListByParent(ctx, parentID, tenantID)
	if err != nil {
		return nil, err
	}

	responses := make([]models.FolderResponse, len(folders))
	for i, folder := range folders {
		responses[i] = s.toFolderResponse(ctx, &folder)
	}

	return responses, nil
}

// GetTree gets the folder tree
func (s *FolderService) GetTree(ctx context.Context, parentID *uuid.UUID, tenantID uuid.UUID, depth int) ([]models.FolderTreeResponse, error) {
	return s.folderRepo.GetTree(ctx, parentID, tenantID, depth)
}

// GetBreadcrumb gets the breadcrumb path for a folder
func (s *FolderService) GetBreadcrumb(ctx context.Context, id uuid.UUID) ([]models.FolderResponse, error) {
	folders, err := s.folderRepo.GetBreadcrumb(ctx, id)
	if err != nil {
		return nil, err
	}

	responses := make([]models.FolderResponse, len(folders))
	for i, folder := range folders {
		responses[i] = s.toFolderResponse(ctx, &folder)
	}

	return responses, nil
}

// GetContents gets folder contents (files and subfolders)
func (s *FolderService) GetContents(ctx context.Context, id *uuid.UUID, tenantID uuid.UUID) (*FolderContents, error) {
	// Get subfolders
	folders, err := s.folderRepo.ListByParent(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}

	// Get files
	files, err := s.fileRepo.ListByFolder(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}

	folderResponses := make([]models.FolderResponse, len(folders))
	for i, folder := range folders {
		folderResponses[i] = s.toFolderResponse(ctx, &folder)
	}

	return &FolderContents{
		Folders: folderResponses,
		Files:   files,
	}, nil
}

// FolderContents represents the contents of a folder
type FolderContents struct {
	Folders []models.FolderResponse `json:"folders"`
	Files   []models.File           `json:"files"`
}

// Move moves a folder to a new parent
func (s *FolderService) Move(ctx context.Context, id, tenantID uuid.UUID, newParentID *uuid.UUID) (*models.Folder, error) {
	folder, err := s.folderRepo.GetByIDAndTenant(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}

	// Validate new parent
	if newParentID != nil {
		if *newParentID == id {
			return nil, fmt.Errorf("cannot move folder into itself")
		}

		// Check that new parent is not a child of this folder
		breadcrumb, err := s.folderRepo.GetBreadcrumb(ctx, *newParentID)
		if err == nil {
			for _, b := range breadcrumb {
				if b.ID == id {
					return nil, fmt.Errorf("cannot move folder into its own child")
				}
			}
		}
	}

	folder.ParentID = newParentID

	if err := s.folderRepo.Update(ctx, folder); err != nil {
		return nil, err
	}

	return folder, nil
}

func (s *FolderService) toFolderResponse(ctx context.Context, folder *models.Folder) models.FolderResponse {
	resp := models.FolderResponse{
		ID:          folder.ID,
		TenantID:    folder.TenantID,
		ParentID:    folder.ParentID,
		Name:        folder.Name,
		Path:        folder.Path,
		Description: folder.Description,
		IsPublic:    folder.IsPublic,
		Metadata:    folder.Metadata,
		CreatedBy:   folder.CreatedBy,
		CreatedAt:   folder.CreatedAt,
		UpdatedAt:   folder.UpdatedAt,
	}

	// Get stats
	stats, err := s.folderRepo.GetFolderStats(ctx, folder.ID)
	if err == nil && stats != nil {
		resp.FileCount = stats.FileCount
		resp.FolderCount = stats.FolderCount
		resp.TotalSize = stats.TotalSize
	}

	return resp
}
