package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/minisource/storage/config"
	"github.com/minisource/storage/internal/image"
	"github.com/minisource/storage/internal/models"
	"github.com/minisource/storage/internal/repository"
	"github.com/minisource/storage/internal/storage"
)

// FileService handles file business logic
type FileService struct {
	fileRepo       *repository.FileRepository
	folderRepo     *repository.FolderRepository
	thumbnailRepo  *repository.ThumbnailRepository
	usageRepo      *repository.StorageUsageRepository
	storageManager *storage.Manager
	imageProcessor *image.Processor
	config         *config.Config
}

// NewFileService creates a new FileService
func NewFileService(
	fileRepo *repository.FileRepository,
	folderRepo *repository.FolderRepository,
	thumbnailRepo *repository.ThumbnailRepository,
	usageRepo *repository.StorageUsageRepository,
	storageManager *storage.Manager,
	imageProcessor *image.Processor,
	cfg *config.Config,
) *FileService {
	return &FileService{
		fileRepo:       fileRepo,
		folderRepo:     folderRepo,
		thumbnailRepo:  thumbnailRepo,
		usageRepo:      usageRepo,
		storageManager: storageManager,
		imageProcessor: imageProcessor,
		config:         cfg,
	}
}

// Upload uploads a file
func (s *FileService) Upload(ctx context.Context, tenantID, uploadedBy uuid.UUID, folderID *uuid.UUID, file *multipart.FileHeader, applicationCode string) (*models.File, error) {
	// Validate file size
	if file.Size > s.config.Upload.MaxFileSize {
		return nil, fmt.Errorf("file size exceeds maximum allowed size")
	}

	// Open the file
	src, err := file.Open()
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer src.Close()

	// Read file content (first 512 bytes for sniffing + full for upload)
	content, err := io.ReadAll(src)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	// Determine content type (prefer sniffing over header)
	contentType := file.Header.Get("Content-Type")
	if s.config.Upload.SniffContentType && len(content) > 0 {
		sniffLen := 512
		if len(content) < sniffLen {
			sniffLen = len(content)
		}
		if sniffedType := http.DetectContentType(content[:sniffLen]); sniffedType != "application/octet-stream" {
			contentType = sniffedType
		}
	}

	// Validate extension
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if len(s.config.Upload.AllowedExtensions) > 0 {
		allowed := false
		for _, allowedExt := range s.config.Upload.AllowedExtensions {
			if ext == strings.ToLower(allowedExt) {
				allowed = true
				break
			}
		}
		if !allowed {
			return nil, fmt.Errorf("file extension not allowed: %s", ext)
		}
	}

	// Prevent path traversal in filename
	safeFilename := filepath.Base(file.Filename)
	if strings.Contains(safeFilename, "..") || filepath.IsAbs(safeFilename) {
		return nil, fmt.Errorf("invalid file name")
	}

	// Validate mime type if restrictions are set
	if len(s.config.Upload.AllowedMimeTypes) > 0 {
		allowed := false
		for _, mime := range s.config.Upload.AllowedMimeTypes {
			if strings.HasPrefix(contentType, mime) {
				allowed = true
				break
			}
		}
		if !allowed {
			return nil, fmt.Errorf("file type not allowed")
		}
	}

	// Calculate hash
	hash := sha256.Sum256(content)
	hashStr := hex.EncodeToString(hash[:])

	// Check for duplicates by hash (within same tenant + application)
	existingFiles, _ := s.fileRepo.GetByHash(ctx, hashStr, tenantID)
	if len(existingFiles) > 0 {
		// Return existing file reference
		return &existingFiles[0], nil
	}

	// Generate storage key (backend-generated, no user filename)
	storageKey := storage.GenerateStorageKey(tenantID, safeFilename)

	// Get provider
	provider := s.storageManager.GetDefault()
	providerType := s.storageManager.GetDefaultType()

	// Upload to storage
	if err := provider.Upload(ctx, storageKey, bytes.NewReader(content), contentType, file.Size); err != nil {
		return nil, fmt.Errorf("failed to upload file: %w", err)
	}

	// Build file path
	var filePath string
	if folderID != nil {
		folder, err := s.folderRepo.GetByIDAndTenant(ctx, *folderID, tenantID)
		if err == nil {
			filePath = folder.Path + "/" + safeFilename
		}
	}
	if filePath == "" {
		filePath = "/" + safeFilename
	}

	// Create file record
	fileRecord := &models.File{
		TenantID:        tenantID,
		ApplicationCode: applicationCode,
		FolderID:        folderID,
		Name:            safeFilename,
		OriginalName:    file.Filename,
		Path:            filePath,
		MimeType:        contentType,
		Extension:       ext,
		Size:            file.Size,
		Hash:            hashStr,
		StorageProvider: providerType,
		StorageKey:      storageKey,
		Visibility:      models.VisibilityPrivate,
		Status:          models.StatusAvailable,
		UploadedBy:      uploadedBy,
		CreatedByUserID: &uploadedBy,
	}

	if err := s.fileRepo.Create(ctx, fileRecord); err != nil {
		// Cleanup storage on failure
		provider.Delete(ctx, storageKey)
		return nil, fmt.Errorf("failed to create file record: %w", err)
	}

	// Update usage
	s.usageRepo.IncrementUsage(ctx, tenantID, file.Size, 1)

	// Generate thumbnails for images
	if models.IsImage(contentType) {
		go s.generateThumbnails(context.Background(), fileRecord, content)
	}

	return fileRecord, nil
}

// GetByID retrieves a file by ID
func (s *FileService) GetByID(ctx context.Context, id uuid.UUID) (*models.File, error) {
	return s.fileRepo.GetByID(ctx, id)
}

// GetByIDAndTenant retrieves a file by ID and tenant
func (s *FileService) GetByIDAndTenant(ctx context.Context, id, tenantID uuid.UUID) (*models.File, error) {
	return s.fileRepo.GetByIDAndTenant(ctx, id, tenantID)
}

// Download downloads a file (tenant-aware)
func (s *FileService) Download(ctx context.Context, id, tenantID uuid.UUID) (io.ReadCloser, *models.File, error) {
	file, err := s.fileRepo.GetByIDAndTenant(ctx, id, tenantID)
	if err != nil {
		return nil, nil, err
	}

	// Check if file is soft-deleted
	if file.IsSoftDeleted() {
		return nil, nil, fmt.Errorf("file has been deleted")
	}

	// Check visibility: private files require tenant access (already validated by GetByIDAndTenant)
	if file.Visibility == models.VisibilityPublic {
		// Public files can be downloaded without further checks
	} else if file.Visibility == models.VisibilityPrivate {
		// Private files require tenant membership (already checked)
	}

	provider, err := s.storageManager.GetProvider(file.StorageProvider)
	if err != nil {
		return nil, nil, err
	}

	reader, err := provider.Download(ctx, file.StorageKey)
	if err != nil {
		return nil, nil, err
	}

	// Increment download counter
	s.fileRepo.IncrementDownloadsByIDAndTenant(ctx, id, tenantID)

	return reader, file, nil
}

// DownloadWithTransform downloads a file with image transformations
func (s *FileService) DownloadWithTransform(ctx context.Context, id, tenantID uuid.UUID, transform models.ImageTransformRequest) ([]byte, string, error) {
	file, err := s.fileRepo.GetByIDAndTenant(ctx, id, tenantID)
	if err != nil {
		return nil, "", err
	}

	// Check if file is an image
	if !models.IsImage(file.MimeType) {
		return nil, "", fmt.Errorf("file is not an image")
	}

	provider, err := s.storageManager.GetProvider(file.StorageProvider)
	if err != nil {
		return nil, "", err
	}

	reader, err := provider.Download(ctx, file.StorageKey)
	if err != nil {
		return nil, "", err
	}
	defer reader.Close()

	// Process image
	data, mimeType, err := s.imageProcessor.Process(ctx, reader, transform)
	if err != nil {
		return nil, "", err
	}

	// Increment download counter
	s.fileRepo.IncrementDownloadsByIDAndTenant(ctx, id, tenantID)

	return data, mimeType, nil
}

// GetThumbnail retrieves a thumbnail
func (s *FileService) GetThumbnail(ctx context.Context, id, tenantID uuid.UUID, size int) (io.ReadCloser, *models.Thumbnail, error) {
	file, err := s.fileRepo.GetByIDAndTenant(ctx, id, tenantID)
	if err != nil {
		return nil, nil, err
	}

	// Find thumbnail of requested size (or closest)
	thumbnails, err := s.thumbnailRepo.GetByFile(ctx, id)
	if err != nil || len(thumbnails) == 0 {
		return nil, nil, fmt.Errorf("no thumbnails available")
	}

	var thumb *models.Thumbnail
	for i := range thumbnails {
		if thumbnails[i].Width == size {
			thumb = &thumbnails[i]
			break
		}
		if thumb == nil || thumbnails[i].Width > size {
			thumb = &thumbnails[i]
		}
	}

	if thumb == nil {
		thumb = &thumbnails[0]
	}

	provider, err := s.storageManager.GetProvider(file.StorageProvider)
	if err != nil {
		return nil, nil, err
	}

	reader, err := provider.Download(ctx, thumb.StorageKey)
	if err != nil {
		return nil, nil, err
	}

	return reader, thumb, nil
}

// Update updates a file
func (s *FileService) Update(ctx context.Context, id, tenantID uuid.UUID, req models.UpdateFileRequest) (*models.File, error) {
	file, err := s.fileRepo.GetByIDAndTenant(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}

	if req.Name != nil && *req.Name != "" {
		file.Name = *req.Name
		// Update path
		dir := filepath.Dir(file.Path)
		file.Path = dir + "/" + *req.Name
	}

	if req.FolderID != nil {
		file.FolderID = req.FolderID
		if req.FolderID != nil {
			folder, err := s.folderRepo.GetByIDAndTenant(ctx, *req.FolderID, tenantID)
			if err == nil {
				file.Path = folder.Path + "/" + file.Name
			}
		}
	}

	if req.IsPublic != nil {
		file.IsPublic = *req.IsPublic
		// Sync visibility
		if *req.IsPublic {
			file.Visibility = models.VisibilityPublic
		} else if file.Visibility == models.VisibilityPublic {
			file.Visibility = models.VisibilityPrivate
		}
	}

	if req.Visibility != nil {
		file.Visibility = *req.Visibility
		// Sync deprecated IsPublic
		file.IsPublic = *req.Visibility == models.VisibilityPublic
	}

	if req.Category != nil {
		file.Category = *req.Category
	}

	if req.EntityType != nil {
		file.EntityType = *req.EntityType
	}

	if req.EntityID != nil {
		file.EntityID = req.EntityID
	}

	if req.Metadata != nil {
		file.Metadata = req.Metadata
	}

	if req.Tags != nil {
		file.Tags = req.Tags
	}

	if req.ExpiresAt != nil {
		file.ExpiresAt = req.ExpiresAt
	}

	if err := s.fileRepo.Update(ctx, file); err != nil {
		return nil, err
	}

	return file, nil
}

// Delete soft-deletes a file (default: soft delete).
// Physical delete from storage is deferred to async cleanup.
func (s *FileService) Delete(ctx context.Context, id, tenantID uuid.UUID) error {
	file, err := s.fileRepo.GetByIDAndTenant(ctx, id, tenantID)
	if err != nil {
		return err
	}

	// Mark as soft-deleted in DB (status + deleted_at)
	file.Status = models.StatusDeleted
	if err := s.fileRepo.Update(ctx, file); err != nil {
		return err
	}

	// Soft delete via GORM (sets deleted_at)
	if err := s.fileRepo.DeleteByIDAndTenant(ctx, id, tenantID); err != nil {
		return err
	}

	// Update usage
	s.usageRepo.DecrementUsage(ctx, tenantID, file.Size, 1)

	return nil
}

// PermanentDelete permanently deletes a file (admin only)
func (s *FileService) PermanentDelete(ctx context.Context, id, tenantID uuid.UUID) error {
	file, err := s.fileRepo.GetByIDAndTenant(ctx, id, tenantID)
	if err != nil {
		return err
	}

	// Delete from storage
	provider, err := s.storageManager.GetProvider(file.StorageProvider)
	if err == nil {
		provider.Delete(ctx, file.StorageKey)
	}

	// Delete thumbnails
	thumbnails, _ := s.thumbnailRepo.GetByFile(ctx, id)
	for _, thumb := range thumbnails {
		if provider != nil {
			provider.Delete(ctx, thumb.StorageKey)
		}
	}
	s.thumbnailRepo.DeleteByFile(ctx, id)

	// Hard delete from DB
	return s.fileRepo.HardDeleteByIDAndTenant(ctx, id, tenantID)
}

// CleanupSoftDeletedFiles purges soft-deleted files (older than olderThan) from storage
// and hard-deletes their records. It is invoked by the background cleanup goroutine.
func (s *FileService) CleanupSoftDeletedFiles(ctx context.Context, olderThan time.Duration, limit int) (int, error) {
	cutoff := time.Now().UTC().Add(-olderThan)
	files, err := s.fileRepo.GetSoftDeletedFiles(ctx, cutoff, limit)
	if err != nil {
		return 0, err
	}

	cleaned := 0
	for i := range files {
		file := &files[i]

		provider, perr := s.storageManager.GetProvider(file.StorageProvider)
		if perr == nil && provider != nil {
			_ = provider.Delete(ctx, file.StorageKey)

			// Delete thumbnails from storage
			thumbnails, _ := s.thumbnailRepo.GetByFile(ctx, file.ID)
			for _, thumb := range thumbnails {
				_ = provider.Delete(ctx, thumb.StorageKey)
			}
		}
		s.thumbnailRepo.DeleteByFile(ctx, file.ID)

		// Hard delete the DB row (tenant-scoped for safety)
		if err := s.fileRepo.HardDeleteByIDAndTenant(ctx, file.ID, file.TenantID); err == nil {
			cleaned++
		}
	}

	return cleaned, nil
}

// List lists files with filters
func (s *FileService) List(ctx context.Context, filter models.FileFilter) (*models.PaginatedResponse[models.FileResponse], error) {
	files, total, err := s.fileRepo.List(ctx, filter)
	if err != nil {
		return nil, err
	}

	responses := make([]models.FileResponse, len(files))
	for i, file := range files {
		responses[i] = s.toFileResponse(ctx, &file)
	}

	totalPages := int(total) / filter.PageSize
	if int(total)%filter.PageSize > 0 {
		totalPages++
	}

	return &models.PaginatedResponse[models.FileResponse]{
		Data:       responses,
		Total:      total,
		Page:       filter.Page,
		PageSize:   filter.PageSize,
		TotalPages: totalPages,
	}, nil
}

// GetURL gets a URL for a file
func (s *FileService) GetURL(ctx context.Context, id, tenantID uuid.UUID, expires time.Duration) (string, error) {
	file, err := s.fileRepo.GetByIDAndTenant(ctx, id, tenantID)
	if err != nil {
		return "", err
	}

	provider, err := s.storageManager.GetProvider(file.StorageProvider)
	if err != nil {
		return "", err
	}

	if expires > 0 {
		return provider.GetSignedURL(ctx, file.StorageKey, expires)
	}
	return provider.GetURL(ctx, file.StorageKey)
}

// Copy copies a file
func (s *FileService) Copy(ctx context.Context, id, tenantID, uploadedBy uuid.UUID, targetFolderID *uuid.UUID, newName string) (*models.File, error) {
	file, err := s.fileRepo.GetByIDAndTenant(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}

	// Generate new storage key
	newStorageKey := storage.GenerateStorageKey(tenantID, newName)

	// Copy in storage
	provider, err := s.storageManager.GetProvider(file.StorageProvider)
	if err != nil {
		return nil, err
	}

	if err := provider.Copy(ctx, file.StorageKey, newStorageKey); err != nil {
		return nil, err
	}

	// Build new path
	var newPath string
	if targetFolderID != nil {
		folder, err := s.folderRepo.GetByIDAndTenant(ctx, *targetFolderID, tenantID)
		if err == nil {
			newPath = folder.Path + "/" + newName
		}
	}
	if newPath == "" {
		newPath = "/" + newName
	}

	// Create new file record
	newFile := &models.File{
		TenantID:        tenantID,
		ApplicationCode: file.ApplicationCode,
		FolderID:        targetFolderID,
		Name:            newName,
		OriginalName:    file.OriginalName,
		Path:            newPath,
		MimeType:        file.MimeType,
		Extension:       file.Extension,
		Size:            file.Size,
		Hash:            file.Hash,
		StorageProvider: file.StorageProvider,
		StorageKey:      newStorageKey,
		Visibility:      file.Visibility,
		Category:        file.Category,
		EntityType:      file.EntityType,
		EntityID:        file.EntityID,
		Status:          models.StatusAvailable,
		IsPublic:        file.IsPublic,
		Metadata:        file.Metadata,
		Tags:            file.Tags,
		UploadedBy:      uploadedBy,
		CreatedByUserID: &uploadedBy,
	}

	if err := s.fileRepo.Create(ctx, newFile); err != nil {
		provider.Delete(ctx, newStorageKey)
		return nil, err
	}

	// Update usage
	s.usageRepo.IncrementUsage(ctx, tenantID, file.Size, 1)

	return newFile, nil
}

func (s *FileService) generateThumbnails(ctx context.Context, file *models.File, content []byte) {
	provider, err := s.storageManager.GetProvider(file.StorageProvider)
	if err != nil {
		return
	}

	for _, size := range s.imageProcessor.GetThumbnailSizes() {
		thumbData, err := s.imageProcessor.GenerateThumbnail(ctx, bytes.NewReader(content), size, size, "jpeg")
		if err != nil {
			continue
		}

		thumbKey := storage.GenerateThumbnailKey(file.StorageKey, size, size, "jpeg")
		if err := provider.Upload(ctx, thumbKey, bytes.NewReader(thumbData), "image/jpeg", int64(len(thumbData))); err != nil {
			continue
		}

		thumb := &models.Thumbnail{
			FileID:     file.ID,
			Width:      size,
			Height:     size,
			Size:       int64(len(thumbData)),
			Format:     "jpeg",
			StorageKey: thumbKey,
		}
		s.thumbnailRepo.Create(ctx, thumb)
	}
}

func (s *FileService) toFileResponse(ctx context.Context, file *models.File) models.FileResponse {
	resp := models.FileResponse{
		ID:              file.ID,
		TenantID:        file.TenantID,
		ApplicationCode: file.ApplicationCode,
		FolderID:        file.FolderID,
		Name:            file.Name,
		OriginalName:    file.OriginalName,
		Path:            file.Path,
		MimeType:        file.MimeType,
		Extension:       file.Extension,
		FileType:        models.GetFileType(file.MimeType),
		Size:            file.Size,
		SizeFormatted:   models.FormatBytes(file.Size),
		Hash:            file.Hash,
		StorageProvider: file.StorageProvider,
		Visibility:      file.Visibility,
		Status:          file.Status,
		OwnerUserID:     file.OwnerUserID,
		IsPublic:        file.IsPublic,
		Metadata:        file.Metadata,
		Tags:            file.Tags,
		VersionNumber:   file.VersionNumber,
		Downloads:       file.Downloads,
		UploadedBy:      file.UploadedBy,
		CreatedByUserID: file.CreatedByUserID,
		ExpiresAt:       file.ExpiresAt,
		LastAccessedAt:  file.LastAccessedAt,
		CreatedAt:       file.CreatedAt,
		UpdatedAt:       file.UpdatedAt,
	}

	if file.Category != "" {
		resp.Category = file.Category
	}
	if file.EntityType != "" {
		resp.EntityType = file.EntityType
		resp.EntityID = file.EntityID
	}

	if file.Folder != nil {
		resp.FolderPath = file.Folder.Path
	}

	// Get URL
	if url, err := s.GetURL(ctx, file.ID, file.TenantID, 0); err == nil {
		resp.URL = url
	}

	// Get thumbnail URL for images
	if models.IsImage(file.MimeType) && len(file.Thumbnails) > 0 {
		if url, err := s.GetURL(ctx, file.Thumbnails[0].FileID, file.TenantID, 0); err == nil {
			resp.ThumbnailURL = url
		}
	}

	return resp
}
