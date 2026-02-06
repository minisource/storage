package middleware

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/minisource/go-common/logging"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/propagation"
)

// RequestLoggerMiddleware logs all requests
func RequestLoggerMiddleware(logger logging.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()

		// Generate request ID
		requestID := c.Get("X-Request-ID")
		if requestID == "" {
			requestID = uuid.New().String()
		}
		c.Set("X-Request-ID", requestID)

		// Process request
		err := c.Next()

		// Log request
		duration := time.Since(start)

		extra := map[logging.ExtraKey]interface{}{
			logging.Method:    c.Method(),
			logging.Path:      c.Path(),
			logging.StatusCode: c.Response().StatusCode(),
			logging.Latency:   duration.Milliseconds(),
			logging.ClientIp:  c.IP(),
		}

		if tenantID := c.Get("X-Tenant-ID"); tenantID != "" {
			extra[logging.TenantID] = tenantID
		}

		if userID := c.Get("X-User-ID"); userID != "" {
			extra[logging.UserID] = userID
		}

		logger.Info(logging.RequestResponse, logging.Api, "request completed", extra)

		return err
	}
}

// TracingMiddleware adds OpenTelemetry tracing
func TracingMiddleware(serviceName string) fiber.Handler {
	tracer := otel.Tracer(serviceName)
	propagator := otel.GetTextMapPropagator()

	return func(c *fiber.Ctx) error {
		// Extract context from headers
		ctx := propagator.Extract(c.Context(), propagation.HeaderCarrier(c.GetReqHeaders()))

		// Start span
		ctx, span := tracer.Start(ctx, c.Method()+" "+c.Path())
		defer span.End()

		// Add attributes
		span.SetAttributes(
			attribute.String("http.method", c.Method()),
			attribute.String("http.url", c.OriginalURL()),
			attribute.String("http.host", c.Hostname()),
		)

		// Set context
		c.SetUserContext(ctx)

		// Process request
		err := c.Next()

		// Add response attributes
		span.SetAttributes(
			attribute.Int("http.status_code", c.Response().StatusCode()),
		)

		return err
	}
}

// CORSMiddleware handles CORS
func CORSMiddleware(allowedOrigins []string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		origin := c.Get("Origin")

		// Check if origin is allowed
		allowed := false
		for _, o := range allowedOrigins {
			if o == "*" || o == origin {
				allowed = true
				break
			}
		}

		if allowed {
			c.Set("Access-Control-Allow-Origin", origin)
			c.Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			c.Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Tenant-ID, X-Request-ID")
			c.Set("Access-Control-Max-Age", "86400")
		}

		if c.Method() == fiber.MethodOptions {
			return c.SendStatus(fiber.StatusNoContent)
		}

		return c.Next()
	}
}
