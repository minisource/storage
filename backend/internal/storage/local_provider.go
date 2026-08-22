package storage

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// LocalProvider implements the Provider interface for local filesystem storage
type LocalProvider struct {
	basePath  string
	publicURL string
}

// NewLocalProvider creates a new local filesystem provider
func NewLocalProvider(cfg ProviderConfig) (*LocalProvider, error) {
	// Ensure base path exists
	if err := os.MkdirAll(cfg.LocalPath, 0755); err != nil {
		return nil, fmt.Errorf("failed to create storage directory: %w", err)
	}

	return &LocalProvider{
		basePath:  cfg.LocalPath,
		publicURL: cfg.PublicURL,
	}, nil
}

// Upload uploads a file to local storage
func (p *LocalProvider) Upload(ctx context.Context, key string, reader io.Reader, contentType string, size int64) error {
	fullPath := p.getFullPath(key)

	// Create directory if needed
	dir := filepath.Dir(fullPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	// Create file
	file, err := os.Create(fullPath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	// Copy data
	_, err = io.Copy(file, reader)
	if err != nil {
		os.Remove(fullPath)
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

// UploadMultipart initiates a multipart upload (simulated for local storage)
func (p *LocalProvider) UploadMultipart(ctx context.Context, key string, contentType string) (string, error) {
	// For local storage, we create a temp directory for parts
	uploadID := fmt.Sprintf("local_%d", time.Now().UnixNano())
	tempDir := p.getTempPath(uploadID)
	if err := os.MkdirAll(tempDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create temp directory: %w", err)
	}
	return uploadID, nil
}

// UploadPart uploads a part of a multipart upload
func (p *LocalProvider) UploadPart(ctx context.Context, key string, uploadID string, partNumber int, reader io.Reader, size int64) (string, error) {
	tempDir := p.getTempPath(uploadID)
	partPath := filepath.Join(tempDir, fmt.Sprintf("part_%05d", partNumber))

	file, err := os.Create(partPath)
	if err != nil {
		return "", fmt.Errorf("failed to create part file: %w", err)
	}
	defer file.Close()

	_, err = io.Copy(file, reader)
	if err != nil {
		return "", fmt.Errorf("failed to write part: %w", err)
	}

	// Return a simple checksum as ETag
	return fmt.Sprintf("part_%d", partNumber), nil
}

// CompleteMultipart completes a multipart upload
func (p *LocalProvider) CompleteMultipart(ctx context.Context, key string, uploadID string, parts []CompletedPart) error {
	tempDir := p.getTempPath(uploadID)
	fullPath := p.getFullPath(key)

	// Create directory if needed
	dir := filepath.Dir(fullPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	// Create final file
	outFile, err := os.Create(fullPath)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer outFile.Close()

	// Concatenate all parts in order
	for _, part := range parts {
		partPath := filepath.Join(tempDir, fmt.Sprintf("part_%05d", part.PartNumber))
		partFile, err := os.Open(partPath)
		if err != nil {
			return fmt.Errorf("failed to open part %d: %w", part.PartNumber, err)
		}

		_, err = io.Copy(outFile, partFile)
		partFile.Close()
		if err != nil {
			return fmt.Errorf("failed to copy part %d: %w", part.PartNumber, err)
		}
	}

	// Clean up temp directory
	os.RemoveAll(tempDir)

	return nil
}

// AbortMultipart aborts a multipart upload
func (p *LocalProvider) AbortMultipart(ctx context.Context, key string, uploadID string) error {
	tempDir := p.getTempPath(uploadID)
	return os.RemoveAll(tempDir)
}

// Download downloads a file from local storage
func (p *LocalProvider) Download(ctx context.Context, key string) (io.ReadCloser, error) {
	fullPath := p.getFullPath(key)
	return os.Open(fullPath)
}

// DownloadRange downloads a range of bytes from a file
func (p *LocalProvider) DownloadRange(ctx context.Context, key string, start, end int64) (io.ReadCloser, error) {
	fullPath := p.getFullPath(key)
	file, err := os.Open(fullPath)
	if err != nil {
		return nil, err
	}

	// Seek to start position
	_, err = file.Seek(start, io.SeekStart)
	if err != nil {
		file.Close()
		return nil, err
	}

	// Return a limited reader wrapped in a ReadCloser
	return &rangeReadCloser{
		file:      file,
		remaining: end - start + 1,
	}, nil
}

type rangeReadCloser struct {
	file      *os.File
	remaining int64
}

func (r *rangeReadCloser) Read(p []byte) (int, error) {
	if r.remaining <= 0 {
		return 0, io.EOF
	}
	if int64(len(p)) > r.remaining {
		p = p[:r.remaining]
	}
	n, err := r.file.Read(p)
	r.remaining -= int64(n)
	return n, err
}

func (r *rangeReadCloser) Close() error {
	return r.file.Close()
}

// Delete deletes a file from local storage
func (p *LocalProvider) Delete(ctx context.Context, key string) error {
	fullPath := p.getFullPath(key)
	return os.Remove(fullPath)
}

// Exists checks if a file exists
func (p *LocalProvider) Exists(ctx context.Context, key string) (bool, error) {
	fullPath := p.getFullPath(key)
	_, err := os.Stat(fullPath)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// GetURL returns a URL for accessing the file
func (p *LocalProvider) GetURL(ctx context.Context, key string) (string, error) {
	if p.publicURL != "" {
		return fmt.Sprintf("%s/%s", p.publicURL, key), nil
	}
	return fmt.Sprintf("/storage/%s", key), nil
}

// GetSignedURL returns a URL (no signing for local storage)
func (p *LocalProvider) GetSignedURL(ctx context.Context, key string, expires time.Duration) (string, error) {
	return p.GetURL(ctx, key)
}

// Copy copies a file within local storage
func (p *LocalProvider) Copy(ctx context.Context, srcKey, dstKey string) error {
	srcPath := p.getFullPath(srcKey)
	dstPath := p.getFullPath(dstKey)

	// Create destination directory
	if err := os.MkdirAll(filepath.Dir(dstPath), 0755); err != nil {
		return err
	}

	srcFile, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer srcFile.Close()

	dstFile, err := os.Create(dstPath)
	if err != nil {
		return err
	}
	defer dstFile.Close()

	_, err = io.Copy(dstFile, srcFile)
	return err
}

// GetMetadata retrieves file metadata
func (p *LocalProvider) GetMetadata(ctx context.Context, key string) (*ObjectMetadata, error) {
	fullPath := p.getFullPath(key)
	info, err := os.Stat(fullPath)
	if err != nil {
		return nil, err
	}

	return &ObjectMetadata{
		ContentLength: info.Size(),
		LastModified:  info.ModTime(),
		Metadata:      make(map[string]string),
	}, nil
}

// List lists objects with a prefix
func (p *LocalProvider) List(ctx context.Context, prefix string, maxKeys int) ([]ObjectInfo, error) {
	var objects []ObjectInfo
	basePath := p.getFullPath(prefix)

	err := filepath.Walk(basePath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // Skip errors
		}

		if len(objects) >= maxKeys {
			return filepath.SkipDir
		}

		if !info.IsDir() {
			relPath, _ := filepath.Rel(p.basePath, path)
			objects = append(objects, ObjectInfo{
				Key:          strings.ReplaceAll(relPath, "\\", "/"),
				Size:         info.Size(),
				LastModified: info.ModTime(),
			})
		}

		return nil
	})

	return objects, err
}

// Type returns the provider type
func (p *LocalProvider) Type() string {
	return "local"
}

// HealthCheck checks if the storage is accessible
func (p *LocalProvider) HealthCheck(ctx context.Context) error {
	_, err := os.Stat(p.basePath)
	return err
}

func (p *LocalProvider) getFullPath(key string) string {
	return filepath.Join(p.basePath, key)
}

func (p *LocalProvider) getTempPath(uploadID string) string {
	return filepath.Join(p.basePath, ".temp", uploadID)
}
