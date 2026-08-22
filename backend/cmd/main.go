package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/minisource/storage/api/router"
	"github.com/minisource/storage/config"
	_ "github.com/minisource/storage/docs" // Swagger docs
	"github.com/minisource/storage/internal/database"
	"github.com/minisource/storage/internal/image"
	"github.com/minisource/storage/internal/repository"
	"github.com/minisource/storage/internal/service"
	"github.com/minisource/storage/internal/storage"
)

// @title Storage Service API
// @version 1.0
// @description File storage and management service for Minisource
// @host localhost:5004
// @BasePath /api/v1
// @schemes http https
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	// Load configuration
	cfg := config.LoadConfig()

	log.Println("Starting Storage Service...")

	// Connect to database
	db, err := database.NewPostgresConnection(cfg.Postgres)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	log.Println("Connected to database")

	if err := database.AutoMigrate(db); err != nil {
		log.Fatalf("Failed to run database migrations: %v", err)
	}
	log.Println("Database migrations applied")

	// Create storage manager
	storageManager, err := storage.NewManager(cfg.Storage)
	if err != nil {
		log.Fatalf("Failed to create storage manager: %v", err)
	}
	log.Println("Storage manager initialized")

	// Create image processor
	imageProcessor := image.NewProcessor(cfg.Image)

	// Create repositories
	fileRepo := repository.NewFileRepository(db)
	folderRepo := repository.NewFolderRepository(db)
	shareRepo := repository.NewShareRepository(db)
	thumbnailRepo := repository.NewThumbnailRepository(db)
	uploadSessionRepo := repository.NewUploadSessionRepository(db)
	settingsRepo := repository.NewSettingsRepository(db)
	usageRepo := repository.NewStorageUsageRepository(db)

	// Create services
	fileService := service.NewFileService(
		fileRepo,
		folderRepo,
		thumbnailRepo,
		usageRepo,
		storageManager,
		imageProcessor,
		cfg,
	)

	folderService := service.NewFolderService(
		folderRepo,
		fileRepo,
		usageRepo,
	)

	shareService := service.NewShareService(
		shareRepo,
		fileRepo,
		fmt.Sprintf("http://localhost:%s", cfg.Server.Port),
	)

	uploadSessionService := service.NewUploadSessionService(
		uploadSessionRepo,
		cfg,
	)

	settingsService := service.NewSettingsService(
		settingsRepo,
		usageRepo,
	)

	// Create services struct
	services := &router.Services{
		FileService:          fileService,
		FolderService:        folderService,
		ShareService:         shareService,
		UploadSessionService: uploadSessionService,
		SettingsService:      settingsService,
		StorageManager:       storageManager,
	}

	// Setup router
	app := router.Setup(cfg, services)

	// Background cleanup: purge soft-deleted files' objects from storage after a grace period.
	go func() {
		interval := cfg.Upload.CleanupInterval
		if interval <= 0 {
			interval = time.Hour
		}
		grace := 24 * time.Hour // keep soft-deleted files recoverable for 24h
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for range ticker.C {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
			n, err := fileService.CleanupSoftDeletedFiles(ctx, grace, 100)
			cancel()
			if err != nil {
				log.Printf("Storage cleanup error: %v", err)
			} else if n > 0 {
				log.Printf("Storage cleanup: purged %d soft-deleted files", n)
			}
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		addr := fmt.Sprintf(":%s", cfg.Server.Port)
		log.Printf("Starting HTTP server on %s", addr)

		if err := app.Listen(addr); err != nil {
			log.Fatalf("Failed to start HTTP server: %v", err)
		}
	}()

	<-quit

	log.Println("Shutting down Storage Service...")

	// Shutdown server with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := app.ShutdownWithContext(ctx); err != nil {
		log.Printf("Failed to gracefully shutdown server: %v", err)
	}

	log.Println("Storage Service stopped")
}
