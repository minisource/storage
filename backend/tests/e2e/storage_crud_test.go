//go:build e2e

package e2e_test

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/minisource/go-common/testing/e2e"
)

func TestStorage_FolderAndFileCRUD(t *testing.T) {
	authURL := e2e.BaseURLFromEnv("AUTH_BASE_URL", "http://127.0.0.1:9001")
	_, _, _, h := e2e.AdminAuthContext(t, authURL, "admin@example.com", "AdminPass123!")

	c := e2e.NewClient(e2e.BaseURLFromEnv("STORAGE_BASE_URL", "http://127.0.0.1:5004"), h)
	c.RequireUp(t, "/health")

	folderName := fmt.Sprintf("e2e-folder-%d", time.Now().UnixNano())
	resp, body, err := c.Do(http.MethodPost, "/api/v1/folders", map[string]any{
		"name": folderName,
	})
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK, http.StatusCreated)
	folderID := e2e.ExtractID(t, body)

	resp, body, err = c.Do(http.MethodGet, "/api/v1/folders/"+folderID, nil)
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK)

	fileContent := []byte("e2e storage file content")
	resp, body, err = c.DoMultipart(http.MethodPost, "/api/v1/files", "file", "e2e.txt", fileContent, map[string]string{
		"folder_id": folderID,
	})
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK, http.StatusCreated)
	fileID := e2e.ExtractID(t, body)

	resp, body, err = c.Do(http.MethodGet, "/api/v1/files/"+fileID, nil)
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK)

	resp, body, err = c.Do(http.MethodGet, "/api/v1/folders/"+folderID+"/contents", nil)
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK)

	resp, body, err = c.Do(http.MethodDelete, "/api/v1/files/"+fileID, nil)
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK, http.StatusNoContent)

	resp, body, err = c.Do(http.MethodDelete, "/api/v1/folders/"+folderID, nil)
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK, http.StatusNoContent)
}

func TestStorage_ServiceTokenList(t *testing.T) {
	authURL := e2e.BaseURLFromEnv("AUTH_BASE_URL", "http://127.0.0.1:9001")
	h := e2e.StorageServiceHeaders(t, authURL)

	c := e2e.NewClient(e2e.BaseURLFromEnv("STORAGE_BASE_URL", "http://127.0.0.1:5004"), h)
	c.RequireUp(t, "/health")

	resp, body, err := c.Do(http.MethodGet, "/api/v1/files", nil)
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK)
}
