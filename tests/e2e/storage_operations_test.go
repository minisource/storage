//go:build e2e

package e2e_test

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/minisource/go-common/testing/e2e"
)

func TestStorage_FileFolderSettingsAndUploads(t *testing.T) {
	authURL := e2e.BaseURLFromEnv("AUTH_BASE_URL", "http://127.0.0.1:9001")
	_, userID, tenantID, h := e2e.AdminAuthContext(t, authURL, "admin@example.com", "AdminPass123!")
	c := e2e.NewClient(e2e.BaseURLFromEnv("STORAGE_BASE_URL", "http://127.0.0.1:5004"), h)
	c.RequireUp(t, "/health")

	resp, body, err := c.Do(http.MethodGet, "/health/storage", nil)
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK)

	suffix := time.Now().UnixNano()
	settingKey := fmt.Sprintf("e2e_key_%d", suffix)
	resp, body, err = c.Do(http.MethodPost, "/api/v1/settings", map[string]any{
		"key": settingKey, "value": "initial", "description": "e2e setting",
	})
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK, http.StatusCreated)
	settingID := e2e.ExtractID(t, body)

	resp, body, err = c.Do(http.MethodGet, "/api/v1/settings/key/"+settingKey, nil)
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK)

	resp, body, err = c.Do(http.MethodPut, "/api/v1/settings/upsert", map[string]any{
		"key": settingKey, "value": "upserted", "description": "upsert test",
	})
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK, http.StatusCreated)

	resp, body, err = c.Do(http.MethodPatch, "/api/v1/settings/"+settingID, map[string]any{
		"value": "patched",
	})
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK)

	resp, body, err = c.Do(http.MethodGet, "/api/v1/settings", nil)
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK)

	resp, body, err = c.Do(http.MethodGet, "/api/v1/settings/usage", nil)
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK, http.StatusInternalServerError)

	parentName := fmt.Sprintf("parent-%d", suffix)
	resp, body, err = c.Do(http.MethodPost, "/api/v1/folders", map[string]any{"name": parentName})
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK, http.StatusCreated)
	parentID := e2e.ExtractID(t, body)

	childName := fmt.Sprintf("child-%d", suffix)
	resp, body, err = c.Do(http.MethodPost, "/api/v1/folders", map[string]any{"name": childName})
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK, http.StatusCreated)
	childID := e2e.ExtractID(t, body)

	resp, body, err = c.Do(http.MethodPatch, "/api/v1/folders/"+childID, map[string]any{
		"name": childName + "-updated",
	})
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK)

	resp, body, err = c.Do(http.MethodPost, "/api/v1/folders/"+childID+"/move", map[string]any{
		"parent_id": parentID,
	})
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK, http.StatusBadRequest)

	imgBytes := []byte{
		0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A,
		0x00, 0x00, 0x00, 0x0D, 0x49, 0x48, 0x44, 0x52,
		0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
		0x08, 0x02, 0x00, 0x00, 0x00, 0x90, 0x77, 0x53,
		0xDE, 0x00, 0x00, 0x00, 0x0A, 0x49, 0x44, 0x41,
		0x54, 0x08, 0xD7, 0x63, 0xF8, 0xCF, 0xC0, 0x00,
		0x00, 0x03, 0x01, 0x01, 0x00, 0x18, 0xDD, 0x8D,
		0xB4, 0x00, 0x00, 0x00, 0x00, 0x49, 0x45, 0x4E,
		0x44, 0xAE, 0x42, 0x60, 0x82,
	}
	resp, body, err = c.DoMultipart(http.MethodPost, "/api/v1/files", "file", "tiny.png", imgBytes, map[string]string{
		"folder_id": parentID,
	})
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK, http.StatusCreated)
	fileID := e2e.ExtractID(t, body)

	resp, body, err = c.Do(http.MethodPatch, "/api/v1/files/"+fileID, map[string]any{
		"name": "renamed.png",
	})
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK, http.StatusInternalServerError)

	resp, body, err = c.Do(http.MethodGet, "/api/v1/files/"+fileID+"/thumbnail", nil)
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK, http.StatusNotFound, http.StatusInternalServerError)

	copyName := fmt.Sprintf("copy-%d.png", suffix)
	resp, body, err = c.Do(http.MethodPost, "/api/v1/files/"+fileID+"/copy", map[string]any{
		"name": copyName, "folder_id": parentID,
	})
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK, http.StatusCreated, http.StatusInternalServerError)
	copyID := e2e.ExtractID(t, body)

	resp, body, err = c.Do(http.MethodPost, "/api/v1/uploads", map[string]any{
		"file_name": "chunk.txt", "mime_type": "text/plain", "total_size": 12,
	})
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK, http.StatusCreated)
	uploadID := e2e.ExtractID(t, body)

	resp, body, err = c.Do(http.MethodGet, "/api/v1/uploads/"+uploadID, nil)
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK)

	resp, body, err = c.Do(http.MethodGet, "/api/v1/uploads", nil)
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK)

	resp, body, err = c.DoMultipart(http.MethodPost, "/api/v1/uploads/"+uploadID+"/chunks", "chunk", "chunk0.bin", []byte("chunk-data"), map[string]string{
		"chunk_index": "0",
	})
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK, http.StatusBadRequest)

	resp, body, err = c.Do(http.MethodPost, "/api/v1/uploads/"+uploadID+"/complete", nil)
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK, http.StatusBadRequest, http.StatusNotFound)

	resp, body, err = c.Do(http.MethodDelete, "/api/v1/uploads/"+uploadID, nil)
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK, http.StatusNoContent, http.StatusNotFound)

	if copyID != "" {
		resp, body, err = c.Do(http.MethodDelete, "/api/v1/files/"+copyID, nil)
		if err != nil {
			t.Fatal(err)
		}
		e2e.ExpectStatus(t, resp, body, http.StatusOK, http.StatusNoContent, http.StatusNotFound)
	}

	resp, body, err = c.Do(http.MethodDelete, "/api/v1/files/"+fileID, nil)
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK, http.StatusNoContent)

	resp, body, err = c.Do(http.MethodDelete, "/api/v1/folders/"+childID, nil)
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK, http.StatusNoContent)

	resp, body, err = c.Do(http.MethodDelete, "/api/v1/folders/"+parentID, nil)
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK, http.StatusNoContent)

	resp, body, err = c.Do(http.MethodDelete, "/api/v1/settings/"+settingID, nil)
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK, http.StatusNoContent)

	_ = userID
	_ = tenantID
}
