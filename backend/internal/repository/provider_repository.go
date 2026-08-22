package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/minisource/storage/internal/models"
	"gorm.io/gorm"
)

// StorageProviderRepository handles storage provider database operations
type StorageProviderRepository struct {
	db *gorm.DB
}

// NewStorageProviderRepository creates a new StorageProviderRepository
func NewStorageProviderRepository(db *gorm.DB) *StorageProviderRepository {
	return &StorageProviderRepository{db: db}
}

// Create creates a new storage provider
func (r *StorageProviderRepository) Create(ctx context.Context, provider *models.StorageProvider) error {
	// If setting as default, unset other defaults first
	if provider.IsDefault {
		if err := r.db.WithContext(ctx).
			Model(&models.StorageProvider{}).
			Where("tenant_id = ? AND is_default = true", provider.TenantID).
			Update("is_default", false).Error; err != nil {
			return err
		}
	}

	return r.db.WithContext(ctx).Create(provider).Error
}

// GetByID retrieves a provider by ID
func (r *StorageProviderRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.StorageProvider, error) {
	var provider models.StorageProvider
	err := r.db.WithContext(ctx).First(&provider, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &provider, nil
}

// GetByIDAndTenant retrieves a provider by ID and tenant
func (r *StorageProviderRepository) GetByIDAndTenant(ctx context.Context, id, tenantID uuid.UUID) (*models.StorageProvider, error) {
	var provider models.StorageProvider
	err := r.db.WithContext(ctx).First(&provider, "id = ? AND tenant_id = ?", id, tenantID).Error
	if err != nil {
		return nil, err
	}
	return &provider, nil
}

// GetDefault retrieves the default provider for a tenant
func (r *StorageProviderRepository) GetDefault(ctx context.Context, tenantID uuid.UUID) (*models.StorageProvider, error) {
	var provider models.StorageProvider
	err := r.db.WithContext(ctx).
		First(&provider, "tenant_id = ? AND is_default = true AND is_active = true", tenantID).Error
	if err != nil {
		return nil, err
	}
	return &provider, nil
}

// GetByType retrieves providers by type for a tenant
func (r *StorageProviderRepository) GetByType(ctx context.Context, tenantID uuid.UUID, providerType string) ([]models.StorageProvider, error) {
	var providers []models.StorageProvider
	err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND type = ? AND is_active = true", tenantID, providerType).
		Find(&providers).Error
	return providers, err
}

// Update updates a provider
func (r *StorageProviderRepository) Update(ctx context.Context, provider *models.StorageProvider) error {
	if provider.IsDefault {
		if err := r.db.WithContext(ctx).
			Model(&models.StorageProvider{}).
			Where("tenant_id = ? AND is_default = true AND id != ?", provider.TenantID, provider.ID).
			Update("is_default", false).Error; err != nil {
			return err
		}
	}
	return r.db.WithContext(ctx).Save(provider).Error
}

// Delete deletes a provider
func (r *StorageProviderRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&models.StorageProvider{}, "id = ?", id).Error
}

// List retrieves all providers for a tenant
func (r *StorageProviderRepository) List(ctx context.Context, tenantID uuid.UUID, activeOnly bool) ([]models.StorageProvider, error) {
	var providers []models.StorageProvider
	query := r.db.WithContext(ctx).Where("tenant_id = ?", tenantID)
	if activeOnly {
		query = query.Where("is_active = true")
	}
	err := query.Order("is_default DESC, name ASC").Find(&providers).Error
	return providers, err
}

// UpdateUsage updates the usage for a provider
func (r *StorageProviderRepository) UpdateUsage(ctx context.Context, id uuid.UUID, deltaBytes int64) error {
	return r.db.WithContext(ctx).
		Model(&models.StorageProvider{}).
		Where("id = ?", id).
		UpdateColumn("usage_bytes", gorm.Expr("usage_bytes + ?", deltaBytes)).
		Error
}

// CheckQuota checks if adding bytes would exceed quota
func (r *StorageProviderRepository) CheckQuota(ctx context.Context, id uuid.UUID, additionalBytes int64) (bool, error) {
	provider, err := r.GetByID(ctx, id)
	if err != nil {
		return false, err
	}

	if provider.QuotaBytes == nil {
		return true, nil // No quota set
	}

	return provider.UsageBytes+additionalBytes <= *provider.QuotaBytes, nil
}

// SettingsRepository handles settings database operations
type SettingsRepository struct {
	db *gorm.DB
}

// NewSettingsRepository creates a new SettingsRepository
func NewSettingsRepository(db *gorm.DB) *SettingsRepository {
	return &SettingsRepository{db: db}
}

// Create creates a new setting
func (r *SettingsRepository) Create(ctx context.Context, setting *models.Setting) error {
	return r.db.WithContext(ctx).Create(setting).Error
}

// GetByID retrieves a setting by ID
func (r *SettingsRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Setting, error) {
	var setting models.Setting
	err := r.db.WithContext(ctx).First(&setting, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &setting, nil
}

// GetByKey retrieves a setting by key and tenant
func (r *SettingsRepository) GetByKey(ctx context.Context, key string, tenantID uuid.UUID) (*models.Setting, error) {
	var setting models.Setting
	err := r.db.WithContext(ctx).First(&setting, "key = ? AND tenant_id = ?", key, tenantID).Error
	if err != nil {
		return nil, err
	}
	return &setting, nil
}

// Update updates a setting
func (r *SettingsRepository) Update(ctx context.Context, setting *models.Setting) error {
	return r.db.WithContext(ctx).Save(setting).Error
}

// Upsert creates or updates a setting
func (r *SettingsRepository) Upsert(ctx context.Context, setting *models.Setting) error {
	return r.db.WithContext(ctx).
		Where("key = ? AND tenant_id = ?", setting.Key, setting.TenantID).
		Assign(models.Setting{
			Value:       setting.Value,
			Type:        setting.Type,
			Description: setting.Description,
			IsSecret:    setting.IsSecret,
		}).
		FirstOrCreate(setting).Error
}

// Delete deletes a setting
func (r *SettingsRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&models.Setting{}, "id = ?", id).Error
}

// DeleteByKey deletes a setting by key
func (r *SettingsRepository) DeleteByKey(ctx context.Context, key string, tenantID uuid.UUID) error {
	return r.db.WithContext(ctx).
		Delete(&models.Setting{}, "key = ? AND tenant_id = ?", key, tenantID).Error
}

// List retrieves all settings for a tenant
func (r *SettingsRepository) List(ctx context.Context, tenantID uuid.UUID) ([]models.Setting, error) {
	var settings []models.Setting
	err := r.db.WithContext(ctx).
		Where("tenant_id = ?", tenantID).
		Order("key ASC").
		Find(&settings).Error
	return settings, err
}

// ListByPrefix retrieves settings by key prefix
func (r *SettingsRepository) ListByPrefix(ctx context.Context, prefix string, tenantID uuid.UUID) ([]models.Setting, error) {
	var settings []models.Setting
	err := r.db.WithContext(ctx).
		Where("tenant_id = ? AND key LIKE ?", tenantID, prefix+"%").
		Order("key ASC").
		Find(&settings).Error
	return settings, err
}

// StorageUsageRepository handles storage usage database operations
type StorageUsageRepository struct {
	db *gorm.DB
}

// NewStorageUsageRepository creates a new StorageUsageRepository
func NewStorageUsageRepository(db *gorm.DB) *StorageUsageRepository {
	return &StorageUsageRepository{db: db}
}

// GetOrCreate gets or creates a storage usage record for a tenant
func (r *StorageUsageRepository) GetOrCreate(ctx context.Context, tenantID uuid.UUID) (*models.StorageUsage, error) {
	var usage models.StorageUsage
	err := r.db.WithContext(ctx).
		Where("tenant_id = ?", tenantID).
		FirstOrCreate(&usage, models.StorageUsage{
			TenantID:     tenantID,
			LastSyncedAt: time.Now(),
		}).Error
	if err != nil {
		return nil, err
	}
	return &usage, nil
}

// Update updates storage usage
func (r *StorageUsageRepository) Update(ctx context.Context, usage *models.StorageUsage) error {
	return r.db.WithContext(ctx).Save(usage).Error
}

// IncrementUsage increments storage usage
func (r *StorageUsageRepository) IncrementUsage(ctx context.Context, tenantID uuid.UUID, bytes int64, fileCount int64) error {
	return r.db.WithContext(ctx).
		Model(&models.StorageUsage{}).
		Where("tenant_id = ?", tenantID).
		Updates(map[string]interface{}{
			"total_bytes": gorm.Expr("total_bytes + ?", bytes),
			"file_count":  gorm.Expr("file_count + ?", fileCount),
		}).Error
}

// DecrementUsage decrements storage usage
func (r *StorageUsageRepository) DecrementUsage(ctx context.Context, tenantID uuid.UUID, bytes int64, fileCount int64) error {
	return r.db.WithContext(ctx).
		Model(&models.StorageUsage{}).
		Where("tenant_id = ?", tenantID).
		Updates(map[string]interface{}{
			"total_bytes": gorm.Expr("GREATEST(total_bytes - ?, 0)", bytes),
			"file_count":  gorm.Expr("GREATEST(file_count - ?, 0)", fileCount),
		}).Error
}

// IncrementFolderCount increments folder count
func (r *StorageUsageRepository) IncrementFolderCount(ctx context.Context, tenantID uuid.UUID, count int64) error {
	return r.db.WithContext(ctx).
		Model(&models.StorageUsage{}).
		Where("tenant_id = ?", tenantID).
		UpdateColumn("folder_count", gorm.Expr("folder_count + ?", count)).Error
}

// DecrementFolderCount decrements folder count
func (r *StorageUsageRepository) DecrementFolderCount(ctx context.Context, tenantID uuid.UUID, count int64) error {
	return r.db.WithContext(ctx).
		Model(&models.StorageUsage{}).
		Where("tenant_id = ?", tenantID).
		UpdateColumn("folder_count", gorm.Expr("GREATEST(folder_count - ?, 0)", count)).Error
}

// SyncUsage synchronizes usage from actual file counts
func (r *StorageUsageRepository) SyncUsage(ctx context.Context, tenantID uuid.UUID, fileRepo *FileRepository, folderRepo *FolderRepository) error {
	totalBytes, fileCount, err := fileRepo.GetStorageUsage(ctx, tenantID)
	if err != nil {
		return err
	}

	var folderCount int64
	if err := r.db.WithContext(ctx).
		Model(&models.Folder{}).
		Where("tenant_id = ?", tenantID).
		Count(&folderCount).Error; err != nil {
		return err
	}

	usage, err := r.GetOrCreate(ctx, tenantID)
	if err != nil {
		return err
	}

	usage.TotalBytes = totalBytes
	usage.FileCount = fileCount
	usage.FolderCount = folderCount
	usage.LastSyncedAt = time.Now()

	return r.Update(ctx, usage)
}
