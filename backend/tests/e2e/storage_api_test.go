//go:build e2e

package e2e_test

import (
	"net/http"
	"testing"

	"github.com/minisource/go-common/testing/e2e"
)

func TestStorage_API(t *testing.T) {
	authURL := e2e.BaseURLFromEnv("AUTH_BASE_URL", "http://127.0.0.1:9001")
	_, _, _, h := e2e.AdminAuthContext(t, authURL, "admin@example.com", "AdminPass123!")

	c := e2e.NewClient(e2e.BaseURLFromEnv("STORAGE_BASE_URL", "http://127.0.0.1:5004"), h)
	c.RequireUp(t, "/health")

	c.RunCases(t, []e2e.Case{
		{Name: "health", Method: http.MethodGet, Path: "/health", WantCode: []int{http.StatusOK}},
		{Name: "ready", Method: http.MethodGet, Path: "/ready", WantCode: []int{http.StatusOK}},
		{Name: "live", Method: http.MethodGet, Path: "/live", WantCode: []int{http.StatusOK}},
		{Name: "storage_health", Method: http.MethodGet, Path: "/health/storage", WantCode: []int{http.StatusOK}},
		{Name: "files_list", Method: http.MethodGet, Path: "/api/v1/files", WantCode: []int{http.StatusOK}},
		{Name: "folders_list", Method: http.MethodGet, Path: "/api/v1/folders", WantCode: []int{http.StatusOK}},
		{Name: "folders_tree", Method: http.MethodGet, Path: "/api/v1/folders/tree", WantCode: []int{http.StatusOK}},
		{Name: "settings_list", Method: http.MethodGet, Path: "/api/v1/settings", WantCode: []int{http.StatusOK}},
		{Name: "shares_list", Method: http.MethodGet, Path: "/api/v1/shares", WantCode: []int{http.StatusOK}},
		{Name: "uploads_list", Method: http.MethodGet, Path: "/api/v1/uploads", WantCode: []int{http.StatusOK}},
		{Name: "settings_usage", Method: http.MethodGet, Path: "/api/v1/settings/usage", WantCode: []int{http.StatusOK, http.StatusInternalServerError}},
	})
}
