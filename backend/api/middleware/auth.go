package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/minisource/go-common/http/middleware"
	"github.com/minisource/go-sdk/auth"
)

const (
	defaultTenantID       = "00000000-0000-0000-0000-000000000001"
	defaultApplicationCode = "storage"
)

// AuthConfig represents authentication middleware configuration
type AuthConfig struct {
	AuthServiceURL string
	ClientID       string
	ClientSecret   string
	SkipPaths      []string
}

// AuthMiddleware validates Bearer tokens via auth service /api/v1/tokens/validate.
func AuthMiddleware(cfg AuthConfig) fiber.Handler {
	authClient := auth.NewClient(auth.ClientConfig{
		BaseURL:      cfg.AuthServiceURL,
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
	})

	return func(c *fiber.Ctx) error {
		path := c.Path()
		for _, skip := range cfg.SkipPaths {
			if strings.HasPrefix(path, skip) {
				return c.Next()
			}
		}

		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"success": false,
				"error":   "Authorization header required",
			})
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"success": false,
				"error":   "Invalid authorization header",
			})
		}

		result, err := authClient.ValidateToken(c.Context(), parts[1])
		if err != nil || result == nil || !result.Valid {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"success": false,
				"error":   "Invalid or expired token",
			})
		}

		scopes := result.Scopes
		if len(scopes) == 0 {
			scopes = append(append([]string{}, result.Roles...), result.Permissions...)
		}
		for _, s := range scopes {
			if s == "super_admin" || s == "admin" || s == "*" {
				scopes = append(scopes, "storage:read", "storage:write", "storage:delete", "storage:share", "storage:admin")
				break
			}
		}

		// Map user-level CRUD permissions (issued by the auth service to
		// regular users as storage:create/list/read/update/delete) onto the
		// action scopes the routes require (storage:write/read/...).
		for _, s := range scopes {
			switch s {
			case "storage:create", "storage:update":
				scopes = append(scopes, "storage:write")
			case "storage:list":
				scopes = append(scopes, "storage:read")
			}
		}

		clientID := result.ClientID
		if clientID == "" {
			clientID = result.UserID
		}

		c.Locals("clientId", clientID)
		c.Locals("scopes", scopes)

		tenantID := c.Get("X-Tenant-ID")
		if tenantID == "" {
			tenantID = defaultTenantID
		}
		c.Locals("tenantId", tenantID)
		c.Request().Header.Set("X-Tenant-ID", tenantID)

		// Resolve application code from header, default to "storage"
		applicationCode := c.Get("X-Application-Code")
		if applicationCode == "" {
			applicationCode = defaultApplicationCode
		}
		c.Locals("applicationCode", applicationCode)
		c.Request().Header.Set("X-Application-Code", applicationCode)

		userID := result.UserID
		if userID == "" {
			userID = c.Get("X-User-ID")
		}
		if userID != "" {
			c.Request().Header.Set("X-User-ID", userID)
		}

		return c.Next()
	}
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
			tenantID = c.Get("X-Tenant-ID")
		}
		if tenantID == "" {
			tenantID = defaultTenantID
			c.Locals("tenantId", tenantID)
		}
		if tenantID == "" {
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
	if tenantID, ok := c.Locals("tenantId").(string); ok && tenantID != "" {
		return tenantID
	}
	return c.Get("X-Tenant-ID")
}

// GetClientID extracts client ID from context
func GetClientID(c *fiber.Ctx) string {
	if clientID, ok := c.Locals("clientId").(string); ok {
		return clientID
	}
	return middleware.GetClientIDFromContext(c)
}

// GetScopes extracts scopes from context
func GetScopes(c *fiber.Ctx) []string {
	if scopes, ok := c.Locals("scopes").([]string); ok {
		return scopes
	}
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

// GetUserID extracts user ID from request headers or token validation context.
func GetUserID(c *fiber.Ctx) string {
	if userID := c.Get("X-User-ID"); userID != "" {
		return userID
	}
	return ""
}

// GetApplicationCode extracts application code from context
func GetApplicationCode(c *fiber.Ctx) string {
	if appCode, ok := c.Locals("applicationCode").(string); ok && appCode != "" {
		return appCode
	}
	if appCode := c.Get("X-Application-Code"); appCode != "" {
		return appCode
	}
	return defaultApplicationCode
}

// ApplicationCodeMiddleware ensures application code is set
func ApplicationCodeMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		appCode := GetApplicationCode(c)
		if appCode == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"success": false,
				"error":   "Application code is required",
			})
		}
		c.Locals("applicationCode", appCode)
		return c.Next()
	}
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
