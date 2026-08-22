package storage

import (
	"context"
	"fmt"
	"sync"

	"github.com/google/uuid"
	"github.com/minisource/storage/config"
)

// Manager manages multiple storage providers
type Manager struct {
	providers    map[string]Provider
	defaultType  string
	mu           sync.RWMutex
	globalConfig config.StorageConfig
}

// NewManager creates a new storage manager
func NewManager(cfg config.StorageConfig) (*Manager, error) {
	m := &Manager{
		providers:    make(map[string]Provider),
		defaultType:  cfg.DefaultProvider,
		globalConfig: cfg,
	}

	// Initialize default providers based on config
	if cfg.DefaultProvider == "local" || cfg.LocalPath != "" {
		localCfg := ProviderConfig{
			Type:      "local",
			LocalPath: cfg.LocalPath,
		}
		provider, err := NewLocalProvider(localCfg)
		if err != nil {
			return nil, fmt.Errorf("failed to initialize local provider: %w", err)
		}
		m.providers["local"] = provider
	}

	if cfg.S3.Endpoint != "" || cfg.S3.AccessKeyID != "" {
		s3Cfg := ProviderConfig{
			Type:            "s3",
			Endpoint:        cfg.S3.Endpoint,
			Region:          cfg.S3.Region,
			Bucket:          cfg.S3.Bucket,
			AccessKeyID:     cfg.S3.AccessKeyID,
			SecretAccessKey: cfg.S3.SecretAccessKey,
			UsePathStyle:    cfg.S3.UsePathStyle,
			PublicURL:       cfg.S3.PublicURL,
		}
		provider, err := NewS3Provider(s3Cfg)
		if err != nil {
			return nil, fmt.Errorf("failed to initialize S3 provider: %w", err)
		}
		m.providers["s3"] = provider
	}

	if len(m.providers) == 0 {
		// Default to local storage if nothing configured
		localCfg := ProviderConfig{
			Type:      "local",
			LocalPath: "./data/uploads",
		}
		provider, err := NewLocalProvider(localCfg)
		if err != nil {
			return nil, fmt.Errorf("failed to initialize default local provider: %w", err)
		}
		m.providers["local"] = provider
		m.defaultType = "local"
	}

	return m, nil
}

// GetProvider retrieves a provider by type
func (m *Manager) GetProvider(providerType string) (Provider, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	provider, ok := m.providers[providerType]
	if !ok {
		return nil, fmt.Errorf("provider not found: %s", providerType)
	}
	return provider, nil
}

// GetDefault returns the default provider
func (m *Manager) GetDefault() Provider {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if provider, ok := m.providers[m.defaultType]; ok {
		return provider
	}

	// Return first available provider
	for _, provider := range m.providers {
		return provider
	}

	return nil
}

// GetDefaultType returns the default provider type
func (m *Manager) GetDefaultType() string {
	return m.defaultType
}

// AddProvider adds a provider dynamically
func (m *Manager) AddProvider(name string, provider Provider) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.providers[name] = provider
}

// RemoveProvider removes a provider
func (m *Manager) RemoveProvider(name string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.providers, name)
}

// ListProviders returns all provider types
func (m *Manager) ListProviders() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	types := make([]string, 0, len(m.providers))
	for t := range m.providers {
		types = append(types, t)
	}
	return types
}

// HealthCheck checks all providers
func (m *Manager) HealthCheck(ctx context.Context) map[string]error {
	m.mu.RLock()
	defer m.mu.RUnlock()

	results := make(map[string]error)
	for name, provider := range m.providers {
		results[name] = provider.HealthCheck(ctx)
	}
	return results
}

// GenerateStorageKey generates a unique storage key for a file
func GenerateStorageKey(tenantID uuid.UUID, filename string) string {
	fileID := uuid.New()
	return fmt.Sprintf("%s/%s/%s", tenantID.String(), fileID.String()[:2], fileID.String())
}

// GenerateThumbnailKey generates a storage key for a thumbnail
func GenerateThumbnailKey(originalKey string, width, height int, format string) string {
	return fmt.Sprintf("thumbnails/%s_%dx%d.%s", originalKey, width, height, format)
}
