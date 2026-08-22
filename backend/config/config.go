package config

import (
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Server      ServerConfig
	Postgres    PostgresConfig
	Storage     StorageConfig
	Image       ImageConfig
	Upload      UploadConfig
	Tracing     TracingConfig
	Auth        AuthConfig
	Tenant      TenantConfig
	Application ApplicationConfig
}

type ServerConfig struct {
	Port         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
}

type PostgresConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
	LogLevel string
}

type StorageConfig struct {
	DefaultProvider string // "s3" or "local"
	LocalPath       string // Path for local storage
	S3              S3Config
}

type S3Config struct {
	Endpoint        string
	Region          string
	AccessKeyID     string
	SecretAccessKey string
	Bucket          string
	UsePathStyle    bool // For MinIO/SILO compatibility
	PublicURL       string
}

type ImageConfig struct {
	MaxWidth         int
	MaxHeight        int
	DefaultQuality   int
	ThumbnailSizes   []int
	AllowedFormats   []string
	EnableWebP       bool
	EnableAVIF       bool
	CacheEnabled     bool
	CacheTTL         time.Duration
	WatermarkPath    string
	WatermarkOpacity float64
}

type UploadConfig struct {
	MaxFileSize        int64
	ChunkSize          int64
	AllowedMimeTypes   []string
	AllowedExtensions  []string
	AllowedCategories  []string
	TempPath           string
	CleanupInterval    time.Duration
	SessionTTL         time.Duration
	SniffContentType   bool
}

type TracingConfig struct {
	Enabled      bool
	ServiceName  string
	OTLPEndpoint string
}

type AuthConfig struct {
	ServiceURL   string
	ClientID     string
	ClientSecret string
}

type TenantConfig struct {
	Enabled                     bool
	RequireTenant               bool
	DefaultTenantID             string
	AllowStandaloneDefaultTenant bool
}

type ApplicationConfig struct {
	DefaultApplicationCode string
	RequireApplicationCode bool
}

func LoadConfig() *Config {
	_ = godotenv.Load()

	return &Config{
		Server: ServerConfig{
			Port:         getEnv("SERVER_PORT", "5004"),
			ReadTimeout:  getDurationEnv("SERVER_READ_TIMEOUT", 30*time.Second),
			WriteTimeout: getDurationEnv("SERVER_WRITE_TIMEOUT", 60*time.Second),
			IdleTimeout:  getDurationEnv("SERVER_IDLE_TIMEOUT", 120*time.Second),
		},
		Postgres: PostgresConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", "postgres"),
			DBName:   getEnv("DB_NAME", "storage"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
			LogLevel: getEnv("DB_LOG_LEVEL", "warn"),
		},
		Storage: StorageConfig{
			DefaultProvider: getEnv("STORAGE_DEFAULT_PROVIDER", "local"),
			LocalPath:       getEnv("STORAGE_LOCAL_PATH", "./data/uploads"),
			S3: S3Config{
				Endpoint:        getEnv("S3_ENDPOINT", ""),
				Region:          getEnv("S3_REGION", "us-east-1"),
				AccessKeyID:     getEnv("S3_ACCESS_KEY_ID", ""),
				SecretAccessKey: getEnv("S3_SECRET_ACCESS_KEY", ""),
				Bucket:          getEnv("S3_BUCKET", "storage"),
				UsePathStyle:    getBoolEnv("S3_USE_PATH_STYLE", true),
				PublicURL:       getEnv("S3_PUBLIC_URL", ""),
			},
		},
		Image: ImageConfig{
			MaxWidth:         getIntEnv("IMAGE_MAX_WIDTH", 4096),
			MaxHeight:        getIntEnv("IMAGE_MAX_HEIGHT", 4096),
			DefaultQuality:   getIntEnv("IMAGE_DEFAULT_QUALITY", 85),
			ThumbnailSizes:   getIntSliceEnv("IMAGE_THUMBNAIL_SIZES", []int{64, 128, 256, 512}),
			AllowedFormats:   getStringSliceEnv("IMAGE_ALLOWED_FORMATS", []string{"jpeg", "jpg", "png", "gif", "webp", "avif"}),
			EnableWebP:       getBoolEnv("IMAGE_ENABLE_WEBP", true),
			EnableAVIF:       getBoolEnv("IMAGE_ENABLE_AVIF", false),
			CacheEnabled:     getBoolEnv("IMAGE_CACHE_ENABLED", true),
			CacheTTL:         getDurationEnv("IMAGE_CACHE_TTL", 24*time.Hour),
			WatermarkPath:    getEnv("IMAGE_WATERMARK_PATH", ""),
			WatermarkOpacity: getFloatEnv("IMAGE_WATERMARK_OPACITY", 0.5),
		},
		Upload: UploadConfig{
			MaxFileSize:        getInt64Env("UPLOAD_MAX_FILE_SIZE", 100*1024*1024), // 100MB
			ChunkSize:          getInt64Env("UPLOAD_CHUNK_SIZE", 5*1024*1024),      // 5MB
			AllowedMimeTypes:   getStringSliceEnv("UPLOAD_ALLOWED_MIME_TYPES", []string{}),
			AllowedExtensions:  getStringSliceEnv("UPLOAD_ALLOWED_EXTENSIONS", []string{".jpg", ".jpeg", ".png", ".webp", ".gif", ".pdf", ".doc", ".docx", ".xls", ".xlsx", ".txt", ".csv", ".zip"}),
			AllowedCategories:  getStringSliceEnv("UPLOAD_ALLOWED_CATEGORIES", []string{"receipt", "avatar", "attachment", "document", "image", "export", "import", "other"}),
			TempPath:           getEnv("UPLOAD_TEMP_PATH", "./data/temp"),
			CleanupInterval:    getDurationEnv("UPLOAD_CLEANUP_INTERVAL", 1*time.Hour),
			SessionTTL:         getDurationEnv("UPLOAD_SESSION_TTL", 24*time.Hour),
			SniffContentType:   getBoolEnv("UPLOAD_SNIFF_CONTENT_TYPE", true),
		},
		Tracing: TracingConfig{
			Enabled:      getBoolEnv("TRACING_ENABLED", false),
			ServiceName:  getEnv("TRACING_SERVICE_NAME", "storage-service"),
			OTLPEndpoint: getEnv("OTEL_EXPORTER_OTLP_ENDPOINT", "localhost:4317"),
		},
		Auth: AuthConfig{
			ServiceURL:   getEnv("AUTH_SERVICE_URL", "http://localhost:5000"),
			ClientID:     getEnv("AUTH_CLIENT_ID", "storage-service"),
			ClientSecret: getEnv("AUTH_CLIENT_SECRET", ""),
		},
		Tenant: TenantConfig{
			Enabled:                     getBoolEnv("TENANT_ENABLED", true),
			RequireTenant:               getBoolEnv("TENANT_REQUIRE_TENANT", true),
			DefaultTenantID:             getEnv("TENANT_DEFAULT_TENANT_ID", ""),
			AllowStandaloneDefaultTenant: getBoolEnv("TENANT_ALLOW_STANDALONE_DEFAULT_TENANT", false),
		},
		Application: ApplicationConfig{
			DefaultApplicationCode: getEnv("APPLICATION_DEFAULT_CODE", "storage"),
			RequireApplicationCode: getBoolEnv("APPLICATION_REQUIRE_CODE", true),
		},
	}
}

func Load() *Config {
	return LoadConfig()
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getIntEnv(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getInt64Env(key string, defaultValue int64) int64 {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.ParseInt(value, 10, 64); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getFloatEnv(key string, defaultValue float64) float64 {
	if value := os.Getenv(key); value != "" {
		if floatValue, err := strconv.ParseFloat(value, 64); err == nil {
			return floatValue
		}
	}
	return defaultValue
}

func getBoolEnv(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolValue, err := strconv.ParseBool(value); err == nil {
			return boolValue
		}
	}
	return defaultValue
}

func getDurationEnv(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}

func getIntSliceEnv(key string, defaultValue []int) []int {
	if value := os.Getenv(key); value != "" {
		parts := strings.Split(value, ",")
		result := make([]int, 0, len(parts))
		for _, part := range parts {
			if intValue, err := strconv.Atoi(strings.TrimSpace(part)); err == nil {
				result = append(result, intValue)
			}
		}
		if len(result) > 0 {
			return result
		}
	}
	return defaultValue
}

func getStringSliceEnv(key string, defaultValue []string) []string {
	if value := os.Getenv(key); value != "" {
		parts := strings.Split(value, ",")
		result := make([]string, 0, len(parts))
		for _, part := range parts {
			if trimmed := strings.TrimSpace(part); trimmed != "" {
				result = append(result, trimmed)
			}
		}
		if len(result) > 0 {
			return result
		}
	}
	return defaultValue
}
