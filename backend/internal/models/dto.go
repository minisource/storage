package models

import (
	"time"

	"github.com/google/uuid"
)

// === File DTOs ===

// CreateFileRequest represents a request to create a file record
type CreateFileRequest struct {
	TenantID        uuid.UUID  `json:"tenant_id" validate:"required"`
	FolderID        *uuid.UUID `json:"folder_id,omitempty"`
	Name            string     `json:"name" validate:"required,max=255"`
	OriginalName    string     `json:"original_name" validate:"required,max=255"`
	MimeType        string     `json:"mime_type" validate:"required"`
	Size            int64      `json:"size" validate:"required,min=0"`
	Hash            string     `json:"hash,omitempty"`
	StorageProvider string     `json:"storage_provider" validate:"required"`
	StorageKey      string     `json:"storage_key" validate:"required"`
	IsPublic        bool       `json:"is_public"`
	Metadata        JSON       `json:"metadata,omitempty"`
	Tags            []string   `json:"tags,omitempty"`
	UploadedBy      uuid.UUID  `json:"uploaded_by" validate:"required"`
	ExpiresAt       *time.Time `json:"expires_at,omitempty"`
}

// UpdateFileRequest represents a request to update a file
type UpdateFileRequest struct {
	Name       *string         `json:"name,omitempty"`
	FolderID   *uuid.UUID      `json:"folder_id,omitempty"`
	IsPublic   *bool           `json:"is_public,omitempty"`
	Visibility *FileVisibility `json:"visibility,omitempty"`
	Category   *string         `json:"category,omitempty"`
	EntityType *string         `json:"entity_type,omitempty"`
	EntityID   *uuid.UUID      `json:"entity_id,omitempty"`
	Metadata   JSON            `json:"metadata,omitempty"`
	Tags       []string        `json:"tags,omitempty"`
	ExpiresAt  *time.Time      `json:"expires_at,omitempty"`
}

// FileFilter represents filters for querying files
type FileFilter struct {
	TenantID        uuid.UUID      `json:"tenant_id"`
	ApplicationCode string         `json:"application_code,omitempty"`
	FolderID        *uuid.UUID     `json:"folder_id,omitempty"`
	Name            string         `json:"name,omitempty"`
	MimeType        string         `json:"mime_type,omitempty"`
	FileType        string         `json:"file_type,omitempty"` // image, video, audio, document, etc
	Category        string         `json:"category,omitempty"`
	EntityType      string         `json:"entity_type,omitempty"`
	EntityID        *uuid.UUID     `json:"entity_id,omitempty"`
	Visibility      *FileVisibility `json:"visibility,omitempty"`
	Status          *FileStatus     `json:"status,omitempty"`
	OwnerUserID     *uuid.UUID     `json:"owner_user_id,omitempty"`
	Tags            []string       `json:"tags,omitempty"`
	IsPublic        *bool          `json:"is_public,omitempty"`
	UploadedBy      *uuid.UUID     `json:"uploaded_by,omitempty"`
	MinSize         *int64         `json:"min_size,omitempty"`
	MaxSize         *int64         `json:"max_size,omitempty"`
	FromDate        *time.Time     `json:"from_date,omitempty"`
	ToDate          *time.Time     `json:"to_date,omitempty"`
	SortBy          string         `json:"sort_by,omitempty"`    // name, size, created_at, updated_at
	SortOrder       string         `json:"sort_order,omitempty"` // asc, desc
	Page            int            `json:"page,omitempty"`
	PageSize        int            `json:"page_size,omitempty"`
}

// FileResponse represents a file in API responses
type FileResponse struct {
	ID              uuid.UUID      `json:"id"`
	TenantID        uuid.UUID      `json:"tenant_id"`
	ApplicationCode string         `json:"application_code"`
	FolderID        *uuid.UUID     `json:"folder_id,omitempty"`
	FolderPath      string         `json:"folder_path,omitempty"`
	Name            string         `json:"name"`
	OriginalName    string         `json:"original_name"`
	Path            string         `json:"path"`
	MimeType        string         `json:"mime_type"`
	Extension       string         `json:"extension,omitempty"`
	FileType        string         `json:"file_type"`
	Size            int64          `json:"size"`
	SizeFormatted   string         `json:"size_formatted"`
	Hash            string         `json:"hash,omitempty"`
	StorageProvider string         `json:"storage_provider"`
	Visibility      FileVisibility `json:"visibility"`
	Category        string         `json:"category,omitempty"`
	EntityType      string         `json:"entity_type,omitempty"`
	EntityID        *uuid.UUID     `json:"entity_id,omitempty"`
	Status          FileStatus     `json:"status"`
	OwnerUserID     *uuid.UUID     `json:"owner_user_id,omitempty"`
	IsPublic        bool           `json:"is_public"`
	Metadata        JSON           `json:"metadata,omitempty"`
	Tags            []string       `json:"tags,omitempty"`
	VersionNumber   int            `json:"version_number"`
	Downloads       int64          `json:"downloads"`
	UploadedBy      uuid.UUID      `json:"uploaded_by"`
	CreatedByUserID *uuid.UUID     `json:"created_by_user_id,omitempty"`
	URL             string         `json:"url,omitempty"`
	ThumbnailURL    string         `json:"thumbnail_url,omitempty"`
	ExpiresAt       *time.Time     `json:"expires_at,omitempty"`
	LastAccessedAt  *time.Time     `json:"last_accessed_at,omitempty"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
}

// === Folder DTOs ===

// CreateFolderRequest represents a request to create a folder
type CreateFolderRequest struct {
	TenantID    uuid.UUID  `json:"tenant_id" validate:"required"`
	ParentID    *uuid.UUID `json:"parent_id,omitempty"`
	Name        string     `json:"name" validate:"required,max=255"`
	Description string     `json:"description,omitempty"`
	IsPublic    bool       `json:"is_public"`
	Metadata    JSON       `json:"metadata,omitempty"`
	CreatedBy   uuid.UUID  `json:"created_by" validate:"required"`
}

// UpdateFolderRequest represents a request to update a folder
type UpdateFolderRequest struct {
	Name        *string    `json:"name,omitempty"`
	Description *string    `json:"description,omitempty"`
	ParentID    *uuid.UUID `json:"parent_id,omitempty"`
	IsPublic    *bool      `json:"is_public,omitempty"`
	Metadata    JSON       `json:"metadata,omitempty"`
}

// FolderFilter represents filters for querying folders
type FolderFilter struct {
	TenantID  uuid.UUID  `json:"tenant_id"`
	ParentID  *uuid.UUID `json:"parent_id,omitempty"`
	Name      string     `json:"name,omitempty"`
	IsPublic  *bool      `json:"is_public,omitempty"`
	CreatedBy *uuid.UUID `json:"created_by,omitempty"`
	SortBy    string     `json:"sort_by,omitempty"`
	SortOrder string     `json:"sort_order,omitempty"`
	Page      int        `json:"page,omitempty"`
	PageSize  int        `json:"page_size,omitempty"`
}

// FolderResponse represents a folder in API responses
type FolderResponse struct {
	ID          uuid.UUID  `json:"id"`
	TenantID    uuid.UUID  `json:"tenant_id"`
	ParentID    *uuid.UUID `json:"parent_id,omitempty"`
	Name        string     `json:"name"`
	Path        string     `json:"path"`
	Description string     `json:"description,omitempty"`
	IsPublic    bool       `json:"is_public"`
	Metadata    JSON       `json:"metadata,omitempty"`
	FileCount   int64      `json:"file_count"`
	FolderCount int64      `json:"folder_count"`
	TotalSize   int64      `json:"total_size"`
	CreatedBy   uuid.UUID  `json:"created_by"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// FolderTreeResponse represents a folder tree
type FolderTreeResponse struct {
	FolderResponse
	Children []FolderTreeResponse `json:"children,omitempty"`
}

// === File Share DTOs ===

// CreateShareRequest represents a request to create a file share
type CreateShareRequest struct {
	FileID       uuid.UUID  `json:"file_id" validate:"required"`
	Password     string     `json:"password,omitempty"`
	ExpiresAt    *time.Time `json:"expires_at,omitempty"`
	MaxDownloads *int       `json:"max_downloads,omitempty"`
	AllowPreview bool       `json:"allow_preview"`
	CreatedBy    uuid.UUID  `json:"created_by" validate:"required"`
}

// ShareResponse represents a file share in API responses
type ShareResponse struct {
	ID           uuid.UUID  `json:"id"`
	FileID       uuid.UUID  `json:"file_id"`
	FileName     string     `json:"file_name"`
	Token        string     `json:"token"`
	ShareURL     string     `json:"share_url"`
	HasPassword  bool       `json:"has_password"`
	ExpiresAt    *time.Time `json:"expires_at,omitempty"`
	MaxDownloads *int       `json:"max_downloads,omitempty"`
	Downloads    int        `json:"downloads"`
	AllowPreview bool       `json:"allow_preview"`
	IsActive     bool       `json:"is_active"`
	CreatedBy    uuid.UUID  `json:"created_by"`
	CreatedAt    time.Time  `json:"created_at"`
}

// === Upload Session DTOs ===

// CreateUploadSessionRequest represents a request to create an upload session
type CreateUploadSessionRequest struct {
	TenantID   uuid.UUID  `json:"tenant_id" validate:"required"`
	FolderID   *uuid.UUID `json:"folder_id,omitempty"`
	FileName   string     `json:"file_name" validate:"required,max=255"`
	MimeType   string     `json:"mime_type" validate:"required"`
	TotalSize  int64      `json:"total_size" validate:"required,min=1"`
	Hash       string     `json:"hash,omitempty"` // Expected hash for verification
	UploadedBy uuid.UUID  `json:"uploaded_by" validate:"required"`
}

// UploadSessionResponse represents an upload session in API responses
type UploadSessionResponse struct {
	ID             uuid.UUID  `json:"id"`
	TenantID       uuid.UUID  `json:"tenant_id"`
	FolderID       *uuid.UUID `json:"folder_id,omitempty"`
	FileName       string     `json:"file_name"`
	MimeType       string     `json:"mime_type"`
	TotalSize      int64      `json:"total_size"`
	ChunkSize      int64      `json:"chunk_size"`
	TotalChunks    int        `json:"total_chunks"`
	UploadedChunks []int      `json:"uploaded_chunks"`
	UploadedSize   int64      `json:"uploaded_size"`
	Progress       float64    `json:"progress"`
	Status         string     `json:"status"`
	ExpiresAt      time.Time  `json:"expires_at"`
	CreatedAt      time.Time  `json:"created_at"`
	UploadedBy     *uuid.UUID `json:"uploaded_by,omitempty"`
}

// === Storage Provider DTOs ===

// CreateStorageProviderRequest represents a request to create a storage provider
type CreateStorageProviderRequest struct {
	TenantID   uuid.UUID `json:"tenant_id" validate:"required"`
	Name       string    `json:"name" validate:"required,max=100"`
	Type       string    `json:"type" validate:"required,oneof=s3 local azure gcs"`
	Config     JSON      `json:"config" validate:"required"`
	IsDefault  bool      `json:"is_default"`
	QuotaBytes *int64    `json:"quota_bytes,omitempty"`
}

// UpdateStorageProviderRequest represents a request to update a storage provider
type UpdateStorageProviderRequest struct {
	Name       *string `json:"name,omitempty"`
	Config     JSON    `json:"config,omitempty"`
	IsDefault  *bool   `json:"is_default,omitempty"`
	IsActive   *bool   `json:"is_active,omitempty"`
	QuotaBytes *int64  `json:"quota_bytes,omitempty"`
}

// StorageProviderResponse represents a storage provider in API responses
type StorageProviderResponse struct {
	ID         uuid.UUID `json:"id"`
	TenantID   uuid.UUID `json:"tenant_id"`
	Name       string    `json:"name"`
	Type       string    `json:"type"`
	IsDefault  bool      `json:"is_default"`
	IsActive   bool      `json:"is_active"`
	UsageBytes int64     `json:"usage_bytes"`
	QuotaBytes *int64    `json:"quota_bytes,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// === Settings DTOs ===

// CreateSettingRequest represents a request to create a setting
type CreateSettingRequest struct {
	TenantID    uuid.UUID `json:"tenant_id" validate:"required"`
	Key         string    `json:"key" validate:"required,max=255"`
	Value       string    `json:"value" validate:"required"`
	Type        string    `json:"type,omitempty"` // string, int, bool, json
	Description string    `json:"description,omitempty"`
	IsSecret    bool      `json:"is_secret"`
}

// UpdateSettingRequest represents a request to update a setting
type UpdateSettingRequest struct {
	Value       *string `json:"value,omitempty"`
	Description *string `json:"description,omitempty"`
}

// SettingResponse represents a setting in API responses
type SettingResponse struct {
	ID          uuid.UUID `json:"id"`
	TenantID    uuid.UUID `json:"tenant_id"`
	Key         string    `json:"key"`
	Value       string    `json:"value"`
	Type        string    `json:"type"`
	Description string    `json:"description,omitempty"`
	IsSecret    bool      `json:"is_secret"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// === Image Transform DTOs ===

// ImageTransformRequest represents image transformation parameters
type ImageTransformRequest struct {
	Width     int    `json:"width,omitempty" query:"w"`
	Height    int    `json:"height,omitempty" query:"h"`
	Quality   int    `json:"quality,omitempty" query:"q"`
	Format    string `json:"format,omitempty" query:"f"`  // jpeg, png, webp, avif
	Fit       string `json:"fit,omitempty" query:"fit"`   // contain, cover, fill, inside, outside
	Blur      int    `json:"blur,omitempty" query:"blur"` // 1-100
	Sharpen   bool   `json:"sharpen,omitempty" query:"sharpen"`
	Grayscale bool   `json:"grayscale,omitempty" query:"grayscale"`
	Flip      bool   `json:"flip,omitempty" query:"flip"`
	Flop      bool   `json:"flop,omitempty" query:"flop"`
	Rotate    int    `json:"rotate,omitempty" query:"rotate"` // 0, 90, 180, 270
	Watermark bool   `json:"watermark,omitempty" query:"watermark"`
}

// === Storage Usage DTOs ===

// StorageUsageResponse represents storage usage in API responses
type StorageUsageResponse struct {
	TenantID        uuid.UUID `json:"tenant_id"`
	TotalBytes      int64     `json:"total_bytes"`
	TotalFormatted  string    `json:"total_formatted"`
	FileCount       int64     `json:"file_count"`
	FolderCount     int64     `json:"folder_count"`
	QuotaBytes      *int64    `json:"quota_bytes,omitempty"`
	QuotaFormatted  string    `json:"quota_formatted,omitempty"`
	UsagePercentage float64   `json:"usage_percentage,omitempty"`
	LastSyncedAt    time.Time `json:"last_synced_at"`
}

// PaginatedResponse represents a paginated response
type PaginatedResponse[T any] struct {
	Data       []T   `json:"data"`
	Total      int64 `json:"total"`
	Page       int   `json:"page"`
	PageSize   int   `json:"page_size"`
	TotalPages int   `json:"total_pages"`
}
