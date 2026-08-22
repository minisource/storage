package storage

import (
	"context"
	"io"
	"time"
)

// Provider defines the interface for storage providers
type Provider interface {
	// Upload uploads a file to storage
	Upload(ctx context.Context, key string, reader io.Reader, contentType string, size int64) error

	// UploadMultipart initiates a multipart upload
	UploadMultipart(ctx context.Context, key string, contentType string) (string, error)

	// UploadPart uploads a part of a multipart upload
	UploadPart(ctx context.Context, key string, uploadID string, partNumber int, reader io.Reader, size int64) (string, error)

	// CompleteMultipart completes a multipart upload
	CompleteMultipart(ctx context.Context, key string, uploadID string, parts []CompletedPart) error

	// AbortMultipart aborts a multipart upload
	AbortMultipart(ctx context.Context, key string, uploadID string) error

	// Download downloads a file from storage
	Download(ctx context.Context, key string) (io.ReadCloser, error)

	// DownloadRange downloads a range of bytes from a file
	DownloadRange(ctx context.Context, key string, start, end int64) (io.ReadCloser, error)

	// Delete deletes a file from storage
	Delete(ctx context.Context, key string) error

	// Exists checks if a file exists
	Exists(ctx context.Context, key string) (bool, error)

	// GetURL returns a URL for accessing the file
	GetURL(ctx context.Context, key string) (string, error)

	// GetSignedURL returns a signed URL with expiration
	GetSignedURL(ctx context.Context, key string, expires time.Duration) (string, error)

	// Copy copies a file within the same provider
	Copy(ctx context.Context, srcKey, dstKey string) error

	// GetMetadata retrieves file metadata
	GetMetadata(ctx context.Context, key string) (*ObjectMetadata, error)

	// List lists objects with a prefix
	List(ctx context.Context, prefix string, maxKeys int) ([]ObjectInfo, error)

	// Type returns the provider type
	Type() string

	// HealthCheck checks if the provider is healthy
	HealthCheck(ctx context.Context) error
}

// CompletedPart represents a completed multipart upload part
type CompletedPart struct {
	PartNumber int
	ETag       string
}

// ObjectMetadata represents file metadata
type ObjectMetadata struct {
	ContentType   string
	ContentLength int64
	ETag          string
	LastModified  time.Time
	Metadata      map[string]string
}

// ObjectInfo represents basic object information
type ObjectInfo struct {
	Key          string
	Size         int64
	LastModified time.Time
	ETag         string
}

// ProviderConfig holds configuration for creating providers
type ProviderConfig struct {
	Type            string
	Endpoint        string
	Region          string
	Bucket          string
	AccessKeyID     string
	SecretAccessKey string
	UsePathStyle    bool
	PublicURL       string
	LocalPath       string
}
