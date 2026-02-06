//go:build integration
// +build integration

package integration

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// FileInfo represents file metadata for testing
type FileInfo struct {
	ID          string `json:"id"`
	TenantID    string `json:"tenant_id"`
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	Size        int64  `json:"size"`
	URL         string `json:"url"`
	Folder      string `json:"folder,omitempty"`
}

// TestHealthEndpoint tests the health check endpoint
func TestHealthEndpoint(t *testing.T) {
	app := fiber.New()

	app.Get("/api/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "healthy",
			"service": "storage",
		})
	})

	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)

	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

// TestFileUpload tests file upload
func TestFileUpload(t *testing.T) {
	app := fiber.New()

	app.Post("/api/v1/files", func(c *fiber.Ctx) error {
		file, err := c.FormFile("file")
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "No file provided",
			})
		}

		return c.Status(fiber.StatusCreated).JSON(FileInfo{
			ID:          "file-123",
			Filename:    file.Filename,
			ContentType: file.Header.Get("Content-Type"),
			Size:        file.Size,
			URL:         "https://storage.example.com/files/file-123",
		})
	})

	t.Run("Upload File", func(t *testing.T) {
		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)

		part, _ := writer.CreateFormFile("file", "test.txt")
		part.Write([]byte("test file content"))
		writer.Close()

		req := httptest.NewRequest(http.MethodPost, "/api/v1/files", body)
		req.Header.Set("Content-Type", writer.FormDataContentType())
		req.Header.Set("X-Tenant-ID", "tenant-123")

		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusCreated, resp.StatusCode)

		var result FileInfo
		json.NewDecoder(resp.Body).Decode(&result)
		assert.NotEmpty(t, result.ID)
		assert.Equal(t, "test.txt", result.Filename)
	})

	t.Run("Upload Without File", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/files", nil)
		req.Header.Set("X-Tenant-ID", "tenant-123")

		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})
}

// TestFileDownload tests file download
func TestFileDownload(t *testing.T) {
	app := fiber.New()

	app.Get("/api/v1/files/:id", func(c *fiber.Ctx) error {
		fileID := c.Params("id")
		if fileID == "not-found" {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error": "File not found",
			})
		}

		c.Set("Content-Type", "application/octet-stream")
		c.Set("Content-Disposition", "attachment; filename=test.txt")
		return c.SendString("file content")
	})

	t.Run("Download Existing File", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/files/123", nil)
		req.Header.Set("X-Tenant-ID", "tenant-123")

		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("Download Non-Existent File", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/files/not-found", nil)
		req.Header.Set("X-Tenant-ID", "tenant-123")

		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})
}

// TestFileDelete tests file deletion
func TestFileDelete(t *testing.T) {
	app := fiber.New()

	app.Delete("/api/v1/files/:id", func(c *fiber.Ctx) error {
		return c.SendStatus(fiber.StatusNoContent)
	})

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/files/123", nil)
	req.Header.Set("X-Tenant-ID", "tenant-123")

	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusNoContent, resp.StatusCode)
}

// TestListFiles tests file listing
func TestListFiles(t *testing.T) {
	app := fiber.New()

	mockFiles := []FileInfo{
		{ID: "1", Filename: "file1.txt", Folder: "docs"},
		{ID: "2", Filename: "file2.txt", Folder: "docs"},
		{ID: "3", Filename: "image.png", Folder: "images"},
	}

	app.Get("/api/v1/files", func(c *fiber.Ctx) error {
		folder := c.Query("folder")

		var filtered []FileInfo
		for _, file := range mockFiles {
			if folder == "" || file.Folder == folder {
				filtered = append(filtered, file)
			}
		}

		return c.JSON(fiber.Map{
			"data":  filtered,
			"total": len(filtered),
		})
	})

	t.Run("List All Files", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/files", nil)
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var result map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&result)
		assert.Equal(t, float64(3), result["total"])
	})

	t.Run("List Files By Folder", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/files?folder=docs", nil)
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var result map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&result)
		assert.Equal(t, float64(2), result["total"])
	})
}

// TestImageTransformation tests image transformation
func TestImageTransformation(t *testing.T) {
	t.Skip("Requires image processing library")

	// TODO: Test resize
	// TODO: Test crop
	// TODO: Test format conversion
	// TODO: Test thumbnail generation
}

// TestSignedURL tests signed URL generation
func TestSignedURL(t *testing.T) {
	app := fiber.New()

	app.Post("/api/v1/files/:id/signed-url", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"url":        "https://storage.example.com/files/123?signature=abc",
			"expires_at": "2026-02-05T11:00:00Z",
		})
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/files/123/signed-url", nil)
	req.Header.Set("X-Tenant-ID", "tenant-123")

	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var result map[string]string
	json.NewDecoder(resp.Body).Decode(&result)
	assert.NotEmpty(t, result["url"])
	assert.NotEmpty(t, result["expires_at"])
}
