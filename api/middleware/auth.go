package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/minisource/go-common/http/middleware"
)

// AuthConfig represents authentication middleware configuration
type AuthConfig struct {
	AuthServiceURL string
	ClientID       string
	ClientSecret   string
	SkipPaths      []string
}

// AuthMiddleware creates an authentication middleware using go-common OAuth introspection
func AuthMiddleware(cfg AuthConfig) fiber.Handler {
	return middleware.OAuthIntrospectionMiddleware(middleware.OAuthIntrospectionConfig{
		Enabled:          true,
		IntrospectionURL: cfg.AuthServiceURL + "/api/v1/oauth/introspect",
		ClientID:         cfg.ClientID,
		ClientSecret:     cfg.ClientSecret,
		SkipPaths:        cfg.SkipPaths,
		TokenLookup:      "header:Authorization",
		AuthScheme:       "Bearer",
	})
}

// ScopeMiddleware validates required scopes
func ScopeMiddleware(requiredScopes ...string) fiber.Handler {
	return middleware.RequireScopes(requiredScopes...)
}

// TenantMiddleware ensures tenant context is set
func TenantMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		tenantID, ok := c.Locals("tenantId").(string)
		if !ok || tenantID == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"success": false,
				"error":   "Tenant ID is required",
			})
		}

		return c.Next()
	}
}

// GetTenantID extracts tenant ID from context
func GetTenantID(c *fiber.Ctx) string {
	tenantID, ok := c.Locals("tenantId").(string)
	if !ok {
		return ""
	}
	return tenantID
}

// GetClientID extracts client ID from context
func GetClientID(c *fiber.Ctx) string {
	return middleware.GetClientIDFromContext(c)
}

// GetScopes extracts scopes from context
func GetScopes(c *fiber.Ctx) []string {
	return middleware.GetScopesFromContext(c)
}

// HasScope checks if the current context has a specific scope
func HasScope(c *fiber.Ctx, scope string) bool {
	scopes := GetScopes(c)
	for _, s := range scopes {
		if s == scope || s == "*" {
			return true
		}
	}
	return false
}

// GetUserID extracts user ID from context (if available in OAuth token)
func GetUserID(c *fiber.Ctx) string {
	introspection := middleware.GetIntrospectionFromContext(c)
	if introspection == nil {
		return ""
	}
	if userID, ok := introspection.Extra["user_id"].(string); ok {
		return userID
	}
	return introspection.Subject
}

// RequireScopes is an alias for ScopeMiddleware
func RequireScopes(scopes ...string) fiber.Handler {
	return ScopeMiddleware(scopes...)
}

// RequireAnyScope creates middleware that requires at least one of the specified scopes
func RequireAnyScope(scopes ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		clientScopes := GetScopes(c)
		
		for _, scope := range scopes {
			for _, clientScope := range clientScopes {
				if clientScope == scope || clientScope == "*" {
					return c.Next()
				}
			}
		}

		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"success": false,
			"error":   "Insufficient scopes: requires one of " + strings.Join(scopes, ", "),
		})
	}
}
