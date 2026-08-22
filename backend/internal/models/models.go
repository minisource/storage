package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// FileVisibility defines who can access a file
type FileVisibility string

const (
	VisibilityPrivate FileVisibility = "private" // Only owner + explicit permissions
	VisibilityTenant  FileVisibility = "tenant"  // All tenant members
	VisibilityPublic  FileVisibility = "public"  // Anyone (no auth)
)

// FileStatus defines the lifecycle status of a file
type FileStatus string

const (
	StatusUploading   FileStatus = "uploading"
	StatusUploaded    FileStatus = "uploaded"
	StatusProcessing  FileStatus = "processing"
	StatusAvailable   FileStatus = "available"
	StatusFailed      FileStatus = "failed"
	StatusDeleted     FileStatus = "deleted"
	StatusQuarantined FileStatus = "quarantined"
)

// File represents a file stored in the system
type File struct {
	ID              uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID        uuid.UUID      `gorm:"type:uuid;not null;index" json:"tenant_id"`
	ApplicationCode string         `gorm:"type:varchar(50);not null;index:idx_files_app_tenant,priority:1" json:"application_code"`
	FolderID        *uuid.UUID     `gorm:"type:uuid;index" json:"folder_id,omitempty"`
	Name            string         `gorm:"type:varchar(255);not null" json:"name"`
	OriginalName    string         `gorm:"type:varchar(255);not null" json:"original_name"`
	Path            string         `gorm:"type:varchar(1024);not null;index" json:"path"`
	MimeType        string         `gorm:"type:varchar(255);not null" json:"mime_type"`
	Extension       string         `gorm:"type:varchar(20)" json:"extension,omitempty"`
	Size            int64          `gorm:"not null" json:"size"`
	Hash            string         `gorm:"type:varchar(64);index" json:"hash"` // SHA-256 hash
	StorageProvider string         `gorm:"type:varchar(50);not null" json:"storage_provider"`
	StorageKey      string         `gorm:"type:varchar(1024);not null" json:"storage_key"` // Key/path in storage
	Visibility      FileVisibility `gorm:"type:varchar(20);default:'private';not null;index" json:"visibility"`
	Category        string         `gorm:"type:varchar(50);index" json:"category,omitempty"`
	EntityType      string         `gorm:"type:varchar(50);index:idx_files_entity,priority:1" json:"entity_type,omitempty"`
	EntityID        *uuid.UUID     `gorm:"type:uuid;index:idx_files_entity,priority:2" json:"entity_id,omitempty"`
	Status          FileStatus     `gorm:"type:varchar(20);default:'uploaded';not null;index" json:"status"`
	OwnerUserID     *uuid.UUID     `gorm:"type:uuid;index" json:"owner_user_id,omitempty"`
	IsPublic        bool           `gorm:"default:false" json:"is_public"` // Deprecated: use Visibility
	Metadata        JSON           `gorm:"type:jsonb" json:"metadata,omitempty"`
	Tags            StringArray    `gorm:"type:text[]" json:"tags,omitempty"`
	VersionNumber   int            `gorm:"default:1" json:"version_number"`
	CurrentVersion  bool           `gorm:"default:true" json:"current_version"`
	ParentFileID    *uuid.UUID     `gorm:"type:uuid;index" json:"parent_file_id,omitempty"` // For versioning
	UploadedBy      uuid.UUID      `gorm:"type:uuid;not null" json:"uploaded_by"`
	CreatedByUserID *uuid.UUID     `gorm:"type:uuid;index" json:"created_by_user_id,omitempty"`
	Downloads       int64          `gorm:"default:0" json:"downloads"`
	LastAccessedAt  *time.Time     `json:"last_accessed_at,omitempty"`
	ExpiresAt       *time.Time     `json:"expires_at,omitempty"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`

	// Relations
	Folder     *Folder     `gorm:"foreignKey:FolderID" json:"folder,omitempty"`
	Versions   []File      `gorm:"foreignKey:ParentFileID" json:"versions,omitempty"`
	Thumbnails []Thumbnail `gorm:"foreignKey:FileID" json:"thumbnails,omitempty"`
	Shares     []FileShare `gorm:"foreignKey:FileID" json:"shares,omitempty"`
}

// IsVisibleToTenant checks if file is accessible to all tenant members
func (f *File) IsVisibleToTenant() bool {
	return f.Visibility == VisibilityTenant || f.Visibility == VisibilityPublic
}

// IsVisibleToPublic checks if file is publicly accessible
func (f *File) IsVisibleToPublic() bool {
	return f.Visibility == VisibilityPublic
}

// IsSoftDeleted checks if file is soft-deleted
func (f *File) IsSoftDeleted() bool {
	return f.DeletedAt.Valid || f.Status == StatusDeleted
}

// Folder represents a folder/directory in the system
type Folder struct {
	ID          uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID    uuid.UUID      `gorm:"type:uuid;not null;index" json:"tenant_id"`
	ParentID    *uuid.UUID     `gorm:"type:uuid;index" json:"parent_id,omitempty"`
	Name        string         `gorm:"type:varchar(255);not null" json:"name"`
	Path        string         `gorm:"type:varchar(1024);not null;index" json:"path"` // Full path from root
	Description string         `gorm:"type:text" json:"description,omitempty"`
	IsPublic    bool           `gorm:"default:false" json:"is_public"`
	Metadata    JSON           `gorm:"type:jsonb" json:"metadata,omitempty"`
	CreatedBy   uuid.UUID      `gorm:"type:uuid;not null" json:"created_by"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`

	// Relations
	Parent   *Folder  `gorm:"foreignKey:ParentID" json:"parent,omitempty"`
	Children []Folder `gorm:"foreignKey:ParentID" json:"children,omitempty"`
	Files    []File   `gorm:"foreignKey:FolderID" json:"files,omitempty"`
}

// FileShare represents a shared link for a file
type FileShare struct {
	ID           uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	FileID       uuid.UUID      `gorm:"type:uuid;not null;index" json:"file_id"`
	Token        string         `gorm:"type:varchar(64);uniqueIndex;not null" json:"token"`
	Password     *string        `gorm:"type:varchar(255)" json:"-"` // Hashed password
	ExpiresAt    *time.Time     `json:"expires_at,omitempty"`
	MaxDownloads *int           `json:"max_downloads,omitempty"`
	Downloads    int            `gorm:"default:0" json:"downloads"`
	AllowPreview bool           `gorm:"default:true" json:"allow_preview"`
	CreatedBy    uuid.UUID      `gorm:"type:uuid;not null" json:"created_by"`
	IsActive     bool           `gorm:"default:true" json:"is_active"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`

	// Relations
	File *File `gorm:"foreignKey:FileID" json:"file,omitempty"`
}

// Thumbnail represents a generated thumbnail for an image file
type Thumbnail struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	FileID     uuid.UUID `gorm:"type:uuid;not null;index" json:"file_id"`
	Width      int       `gorm:"not null" json:"width"`
	Height     int       `gorm:"not null" json:"height"`
	Size       int64     `gorm:"not null" json:"size"`
	Format     string    `gorm:"type:varchar(20);not null" json:"format"`
	StorageKey string    `gorm:"type:varchar(1024);not null" json:"storage_key"`
	Quality    int       `gorm:"default:85" json:"quality"`
	CreatedAt  time.Time `json:"created_at"`

	// Relations
	File *File `gorm:"foreignKey:FileID" json:"file,omitempty"`
}

// UploadSession represents a chunked upload session
type UploadSession struct {
	ID             uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID       uuid.UUID  `gorm:"type:uuid;not null;index" json:"tenant_id"`
	FolderID       *uuid.UUID `gorm:"type:uuid" json:"folder_id,omitempty"`
	FileName       string     `gorm:"type:varchar(255);not null" json:"file_name"`
	MimeType       string     `gorm:"type:varchar(255);not null" json:"mime_type"`
	TotalSize      int64      `gorm:"not null" json:"total_size"`
	ChunkSize      int64      `gorm:"not null" json:"chunk_size"`
	TotalChunks    int        `gorm:"not null" json:"total_chunks"`
	UploadedChunks IntArray   `gorm:"type:int[]" json:"uploaded_chunks"`
	UploadedSize   int64      `gorm:"default:0" json:"uploaded_size"`
	TempPath       string     `gorm:"type:varchar(1024)" json:"temp_path"`
	Hash           string     `gorm:"type:varchar(64)" json:"hash,omitempty"` // Expected hash
	UploadedBy     uuid.UUID  `gorm:"type:uuid;not null" json:"uploaded_by"`
	Status         string     `gorm:"type:varchar(20);default:'pending'" json:"status"` // pending, uploading, completed, failed
	ExpiresAt      time.Time  `gorm:"not null" json:"expires_at"`
	CompletedAt    *time.Time `json:"completed_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

// StorageProvider represents a storage provider configuration
type StorageProvider struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID   uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`
	Name       string    `gorm:"type:varchar(100);not null" json:"name"`
	Type       string    `gorm:"type:varchar(50);not null" json:"type"` // s3, local, azure, gcs
	Config     JSON      `gorm:"type:jsonb;not null" json:"config"`     // Encrypted config
	IsDefault  bool      `gorm:"default:false" json:"is_default"`
	IsActive   bool      `gorm:"default:true" json:"is_active"`
	UsageBytes int64     `gorm:"default:0" json:"usage_bytes"`
	QuotaBytes *int64    `json:"quota_bytes,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// Setting represents a key-value setting
type Setting struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID    uuid.UUID `gorm:"type:uuid;not null;index" json:"tenant_id"`
	Key         string    `gorm:"type:varchar(255);not null;uniqueIndex:idx_settings_tenant_key" json:"key"`
	Value       string    `gorm:"type:text;not null" json:"value"`
	Type        string    `gorm:"type:varchar(50);default:'string'" json:"type"` // string, int, bool, json
	Description string    `gorm:"type:text" json:"description,omitempty"`
	IsSecret    bool      `gorm:"default:false" json:"is_secret"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// StorageUsage tracks storage usage per tenant
type StorageUsage struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	TenantID     uuid.UUID `gorm:"type:uuid;not null;uniqueIndex" json:"tenant_id"`
	TotalBytes   int64     `gorm:"default:0" json:"total_bytes"`
	FileCount    int64     `gorm:"default:0" json:"file_count"`
	FolderCount  int64     `gorm:"default:0" json:"folder_count"`
	QuotaBytes   *int64    `json:"quota_bytes,omitempty"`
	LastSyncedAt time.Time `json:"last_synced_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
