package router

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/swagger"
	"github.com/minisource/storage/api/middleware"
	"github.com/minisource/storage/config"
	"github.com/minisource/storage/internal/handler"
	"github.com/minisource/storage/internal/service"
	"github.com/minisource/storage/internal/storage"
)

// Services holds all service instances
type Services struct {
	FileService          *service.FileService
	FolderService        *service.FolderService
	ShareService         *service.ShareService
	UploadSessionService *service.UploadSessionService
	SettingsService      *service.SettingsService
	StorageManager       *storage.Manager
}

// Setup sets up the router with all routes
func Setup(cfg *config.Config, services *Services) *fiber.App {
	app := fiber.New(fiber.Config{
		BodyLimit:               int(cfg.Upload.MaxFileSize),
		StreamRequestBody:       true,
		DisableStartupMessage:   true,
		EnableTrustedProxyCheck: true,
	})

	// Global middleware
	app.Use(recover.New())
	app.Use(middleware.CORSMiddleware([]string{"*"}))
	app.Use(middleware.TracingMiddleware("storage-service"))

	// Create handlers
	fileHandler := handler.NewFileHandler(services.FileService, services.FolderService)
	folderHandler := handler.NewFolderHandler(services.FolderService)
	shareHandler := handler.NewShareHandler(services.ShareService, services.FileService)
	uploadHandler := handler.NewUploadHandler(services.UploadSessionService, services.FileService)
	settingsHandler := handler.NewSettingsHandler(services.SettingsService)
	healthHandler := handler.NewHealthHandler(services.StorageManager)

	// Swagger route
	app.Get("/swagger/*", swagger.HandlerDefault)

	// Health routes (no auth)
	app.Get("/health", healthHandler.Health)
	app.Get("/ready", healthHandler.Ready)
	app.Get("/live", healthHandler.Live)
	app.Get("/health/storage", healthHandler.StorageHealth)

	// Public share routes (no auth)
	app.Get("/share/:token", shareHandler.AccessShare)
	app.Get("/share/:token/download", shareHandler.DownloadShared)

	// Auth middleware configuration
	authConfig := middleware.AuthConfig{
		AuthServiceURL: cfg.Auth.ServiceURL,
		ClientID:       cfg.Auth.ClientID,
		ClientSecret:   cfg.Auth.ClientSecret,
		SkipPaths: []string{
			"/health",
			"/ready",
			"/live",
			"/share/",
		},
	}

	// API routes with authentication, tenant, and application code
	api := app.Group("/api/v1",
		middleware.AuthMiddleware(authConfig),
		middleware.TenantMiddleware(),
		middleware.ApplicationCodeMiddleware(),
	)

	// File routes
	files := api.Group("/files")
	files.Post("", middleware.ScopeMiddleware("storage:write"), fileHandler.Upload)
	files.Get("", middleware.ScopeMiddleware("storage:read"), fileHandler.List)
	files.Get("/:id", middleware.ScopeMiddleware("storage:read"), fileHandler.Get)
	files.Get("/:id/download", middleware.ScopeMiddleware("storage:read"), fileHandler.Download)
	files.Get("/:id/thumbnail", middleware.ScopeMiddleware("storage:read"), fileHandler.GetThumbnail)
	files.Get("/:id/url", middleware.ScopeMiddleware("storage:read"), fileHandler.GetURL)
	files.Patch("/:id", middleware.ScopeMiddleware("storage:write"), fileHandler.Update)
	files.Delete("/:id", middleware.ScopeMiddleware("storage:delete"), fileHandler.Delete)
	files.Post("/:id/copy", middleware.ScopeMiddleware("storage:write"), fileHandler.Copy)
	files.Get("/:file_id/shares", middleware.ScopeMiddleware("storage:read"), shareHandler.GetByFile)

	// Folder routes
	folders := api.Group("/folders")
	folders.Post("", middleware.ScopeMiddleware("storage:write"), folderHandler.Create)
	folders.Get("", middleware.ScopeMiddleware("storage:read"), folderHandler.List)
	folders.Get("/tree", middleware.ScopeMiddleware("storage:read"), folderHandler.GetTree)
	folders.Get("/:id", middleware.ScopeMiddleware("storage:read"), folderHandler.Get)
	folders.Get("/:id/breadcrumb", middleware.ScopeMiddleware("storage:read"), folderHandler.GetBreadcrumb)
	folders.Get("/:id/contents", middleware.ScopeMiddleware("storage:read"), folderHandler.GetContents)
	folders.Patch("/:id", middleware.ScopeMiddleware("storage:write"), folderHandler.Update)
	folders.Delete("/:id", middleware.ScopeMiddleware("storage:delete"), folderHandler.Delete)
	folders.Post("/:id/move", middleware.ScopeMiddleware("storage:write"), folderHandler.Move)

	// Share routes
	shares := api.Group("/shares")
	shares.Post("", middleware.ScopeMiddleware("storage:share"), shareHandler.Create)
	shares.Get("", middleware.ScopeMiddleware("storage:read"), shareHandler.ListByCreator)
	shares.Get("/:id", middleware.ScopeMiddleware("storage:read"), shareHandler.Get)
	shares.Delete("/:id", middleware.ScopeMiddleware("storage:delete"), shareHandler.Delete)
	shares.Post("/:id/deactivate", middleware.ScopeMiddleware("storage:share"), shareHandler.Deactivate)

	// Upload session routes (chunked uploads)
	uploads := api.Group("/uploads")
	uploads.Post("", middleware.ScopeMiddleware("storage:write"), uploadHandler.CreateSession)
	uploads.Get("", middleware.ScopeMiddleware("storage:read"), uploadHandler.ListSessions)
	uploads.Get("/:id", middleware.ScopeMiddleware("storage:read"), uploadHandler.GetSession)
	uploads.Post("/:id/chunks", middleware.ScopeMiddleware("storage:write"), uploadHandler.UploadChunk)
	uploads.Post("/:id/complete", middleware.ScopeMiddleware("storage:write"), uploadHandler.CompleteUpload)
	uploads.Delete("/:id", middleware.ScopeMiddleware("storage:write"), uploadHandler.CancelUpload)

	// Settings routes
	settings := api.Group("/settings")
	settings.Post("", middleware.ScopeMiddleware("storage:admin"), settingsHandler.Create)
	settings.Get("", middleware.ScopeMiddleware("storage:admin"), settingsHandler.List)
	settings.Get("/usage", middleware.ScopeMiddleware("storage:read"), settingsHandler.GetStorageUsage)
	settings.Get("/key/:key", middleware.ScopeMiddleware("storage:admin"), settingsHandler.GetByKey)
	settings.Put("/upsert", middleware.ScopeMiddleware("storage:admin"), settingsHandler.Upsert)
	settings.Patch("/:id", middleware.ScopeMiddleware("storage:admin"), settingsHandler.Update)
	settings.Delete("/:id", middleware.ScopeMiddleware("storage:admin"), settingsHandler.Delete)

	return app
}
