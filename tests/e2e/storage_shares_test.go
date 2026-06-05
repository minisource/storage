//go:build e2e

package e2e_test

import (
	"net/http"
	"testing"

	"github.com/minisource/go-common/testing/e2e"
)

func TestStorage_ShareCreateAndPublicAccess(t *testing.T) {
	authURL := e2e.BaseURLFromEnv("AUTH_BASE_URL", "http://127.0.0.1:9001")
	_, _, _, h := e2e.AdminAuthContext(t, authURL, "admin@example.com", "AdminPass123!")

	c := e2e.NewClient(e2e.BaseURLFromEnv("STORAGE_BASE_URL", "http://127.0.0.1:5004"), h)
	c.RequireUp(t, "/health")

	fileContent := []byte("e2e share file content")
	resp, body, err := c.DoMultipart(http.MethodPost, "/api/v1/files", "file", "share-e2e.txt", fileContent, nil)
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK, http.StatusCreated)
	fileID := e2e.ExtractID(t, body)

	resp, body, err = c.Do(http.MethodPost, "/api/v1/shares", map[string]any{
		"file_id":       fileID,
		"allow_preview": true,
	})
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK, http.StatusCreated)

	var parsed map[string]any
	e2e.ParseJSON(t, body, &parsed)
	token := e2e.GetString(parsed, "data", "token")
	if token == "" {
		token = e2e.GetString(parsed, "result", "token")
	}
	if token == "" {
		token = e2e.GetString(parsed, "token")
	}
	shareID := e2e.GetString(parsed, "data", "id")
	if shareID == "" {
		shareID = e2e.GetString(parsed, "result", "id")
	}
	if shareID == "" {
		shareID = e2e.ExtractID(t, body)
	}
	if token == "" {
		t.Fatalf("no share token in response: %s", string(body))
	}

	public := e2e.NewClient(c.BaseURL, nil)
	resp, body, err = public.Do(http.MethodGet, "/share/"+token, nil)
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK)

	resp, body, err = c.Do(http.MethodGet, "/api/v1/shares/"+shareID, nil)
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK)

	resp, body, err = c.Do(http.MethodGet, "/api/v1/shares", nil)
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK)

	resp, body, err = public.Do(http.MethodGet, "/share/"+token+"/download", nil)
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK)

	resp, body, err = c.Do(http.MethodGet, "/api/v1/files/"+fileID+"/shares", nil)
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK)

	resp, body, err = c.Do(http.MethodPost, "/api/v1/shares/"+shareID+"/deactivate", nil)
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK)

	resp, body, err = public.Do(http.MethodGet, "/share/"+token, nil)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode == http.StatusOK {
		t.Fatal("deactivated share should not be publicly accessible")
	}

	resp, body, err = c.Do(http.MethodDelete, "/api/v1/shares/"+shareID, nil)
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK, http.StatusNoContent)

	resp, body, err = c.Do(http.MethodDelete, "/api/v1/files/"+fileID, nil)
	if err != nil {
		t.Fatal(err)
	}
	e2e.ExpectStatus(t, resp, body, http.StatusOK, http.StatusNoContent)
}
