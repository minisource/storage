//go:build e2e

package e2e_test

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/minisource/go-common/testing/e2e"
)

func TestStorage_SwaggerRouteSmoke(t *testing.T) {
	authURL := e2e.BaseURLFromEnv("AUTH_BASE_URL", "http://127.0.0.1:9001")
	_, _, _, h := e2e.AdminAuthContext(t, authURL, "admin@example.com", "AdminPass123!")
	c := e2e.NewClient(e2e.BaseURLFromEnv("STORAGE_BASE_URL", "http://127.0.0.1:5004"), h)
	c.RequireUp(t, "/health")
	_, file, _, _ := runtime.Caller(0)
	doc := filepath.Join(filepath.Dir(file), "..", "..", "docs", "swagger.json")
	e2e.RunSwaggerSmoke(t, c, doc, h, false)
}
