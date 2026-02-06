package service

import (
	"context"
	"encoding/json"
	"strconv"

	"github.com/google/uuid"
	"github.com/minisource/storage/internal/models"
	"github.com/minisource/storage/internal/repository"
)

// SettingsService handles settings business logic
type SettingsService struct {
	settingsRepo *repository.SettingsRepository
	usageRepo    *repository.StorageUsageRepository
}

// NewSettingsService creates a new SettingsService
func NewSettingsService(
	settingsRepo *repository.SettingsRepository,
	usageRepo *repository.StorageUsageRepository,
) *SettingsService {
	return &SettingsService{
		settingsRepo: settingsRepo,
		usageRepo:    usageRepo,
	}
}

// Create creates a new setting
func (s *SettingsService) Create(ctx context.Context, req models.CreateSettingRequest) (*models.SettingResponse, error) {
	if req.Type == "" {
		req.Type = "string"
	}

	setting := &models.Setting{
		TenantID:    req.TenantID,
		Key:         req.Key,
		Value:       req.Value,
		Type:        req.Type,
		Description: req.Description,
		IsSecret:    req.IsSecret,
	}

	if err := s.settingsRepo.Create(ctx, setting); err != nil {
		return nil, err
	}

	return s.toSettingResponse(setting), nil
}

// GetByKey retrieves a setting by key
func (s *SettingsService) GetByKey(ctx context.Context, key string, tenantID uuid.UUID) (*models.SettingResponse, error) {
	setting, err := s.settingsRepo.GetByKey(ctx, key, tenantID)
	if err != nil {
		return nil, err
	}
	return s.toSettingResponse(setting), nil
}

// GetByID retrieves a setting by ID
func (s *SettingsService) GetByID(ctx context.Context, id uuid.UUID) (*models.SettingResponse, error) {
	setting, err := s.settingsRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return s.toSettingResponse(setting), nil
}

// Update updates a setting
func (s *SettingsService) Update(ctx context.Context, id uuid.UUID, req models.UpdateSettingRequest) (*models.SettingResponse, error) {
	setting, err := s.settingsRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Value != nil {
		setting.Value = *req.Value
	}

	if req.Description != nil {
		setting.Description = *req.Description
	}

	if err := s.settingsRepo.Update(ctx, setting); err != nil {
		return nil, err
	}

	return s.toSettingResponse(setting), nil
}

// Upsert creates or updates a setting
func (s *SettingsService) Upsert(ctx context.Context, req models.CreateSettingRequest) (*models.SettingResponse, error) {
	if req.Type == "" {
		req.Type = "string"
	}

	setting := &models.Setting{
		TenantID:    req.TenantID,
		Key:         req.Key,
		Value:       req.Value,
		Type:        req.Type,
		Description: req.Description,
		IsSecret:    req.IsSecret,
	}

	if err := s.settingsRepo.Upsert(ctx, setting); err != nil {
		return nil, err
	}

	return s.toSettingResponse(setting), nil
}

// Delete deletes a setting
func (s *SettingsService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.settingsRepo.Delete(ctx, id)
}

// DeleteByKey deletes a setting by key
func (s *SettingsService) DeleteByKey(ctx context.Context, key string, tenantID uuid.UUID) error {
	return s.settingsRepo.DeleteByKey(ctx, key, tenantID)
}

// List lists all settings for a tenant
func (s *SettingsService) List(ctx context.Context, tenantID uuid.UUID) ([]models.SettingResponse, error) {
	settings, err := s.settingsRepo.List(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	responses := make([]models.SettingResponse, len(settings))
	for i, setting := range settings {
		responses[i] = *s.toSettingResponse(&setting)
	}

	return responses, nil
}

// ListByPrefix lists settings by key prefix
func (s *SettingsService) ListByPrefix(ctx context.Context, prefix string, tenantID uuid.UUID) ([]models.SettingResponse, error) {
	settings, err := s.settingsRepo.ListByPrefix(ctx, prefix, tenantID)
	if err != nil {
		return nil, err
	}

	responses := make([]models.SettingResponse, len(settings))
	for i, setting := range settings {
		responses[i] = *s.toSettingResponse(&setting)
	}

	return responses, nil
}

// GetStorageUsage retrieves storage usage for a tenant
func (s *SettingsService) GetStorageUsage(ctx context.Context, tenantID uuid.UUID) (*models.StorageUsageResponse, error) {
	usage, err := s.usageRepo.GetOrCreate(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	response := &models.StorageUsageResponse{
		TenantID:       usage.TenantID,
		TotalBytes:     usage.TotalBytes,
		TotalFormatted: models.FormatBytes(usage.TotalBytes),
		FileCount:      usage.FileCount,
		FolderCount:    usage.FolderCount,
		QuotaBytes:     usage.QuotaBytes,
		LastSyncedAt:   usage.LastSyncedAt,
	}

	if usage.QuotaBytes != nil && *usage.QuotaBytes > 0 {
		response.QuotaFormatted = models.FormatBytes(*usage.QuotaBytes)
		response.UsagePercentage = float64(usage.TotalBytes) / float64(*usage.QuotaBytes) * 100
	}

	return response, nil
}

// Helper methods for typed settings

// GetString gets a string setting
func (s *SettingsService) GetString(ctx context.Context, key string, tenantID uuid.UUID, defaultValue string) string {
	setting, err := s.settingsRepo.GetByKey(ctx, key, tenantID)
	if err != nil {
		return defaultValue
	}
	return setting.Value
}

// GetInt gets an integer setting
func (s *SettingsService) GetInt(ctx context.Context, key string, tenantID uuid.UUID, defaultValue int) int {
	setting, err := s.settingsRepo.GetByKey(ctx, key, tenantID)
	if err != nil {
		return defaultValue
	}
	val, err := strconv.Atoi(setting.Value)
	if err != nil {
		return defaultValue
	}
	return val
}

// GetBool gets a boolean setting
func (s *SettingsService) GetBool(ctx context.Context, key string, tenantID uuid.UUID, defaultValue bool) bool {
	setting, err := s.settingsRepo.GetByKey(ctx, key, tenantID)
	if err != nil {
		return defaultValue
	}
	val, err := strconv.ParseBool(setting.Value)
	if err != nil {
		return defaultValue
	}
	return val
}

// GetJSON gets a JSON setting
func (s *SettingsService) GetJSON(ctx context.Context, key string, tenantID uuid.UUID, target interface{}) error {
	setting, err := s.settingsRepo.GetByKey(ctx, key, tenantID)
	if err != nil {
		return err
	}
	return json.Unmarshal([]byte(setting.Value), target)
}

// SetString sets a string setting
func (s *SettingsService) SetString(ctx context.Context, key, value string, tenantID uuid.UUID) error {
	return s.settingsRepo.Upsert(ctx, &models.Setting{
		TenantID: tenantID,
		Key:      key,
		Value:    value,
		Type:     "string",
	})
}

// SetInt sets an integer setting
func (s *SettingsService) SetInt(ctx context.Context, key string, value int, tenantID uuid.UUID) error {
	return s.settingsRepo.Upsert(ctx, &models.Setting{
		TenantID: tenantID,
		Key:      key,
		Value:    strconv.Itoa(value),
		Type:     "int",
	})
}

// SetBool sets a boolean setting
func (s *SettingsService) SetBool(ctx context.Context, key string, value bool, tenantID uuid.UUID) error {
	return s.settingsRepo.Upsert(ctx, &models.Setting{
		TenantID: tenantID,
		Key:      key,
		Value:    strconv.FormatBool(value),
		Type:     "bool",
	})
}

// SetJSON sets a JSON setting
func (s *SettingsService) SetJSON(ctx context.Context, key string, value interface{}, tenantID uuid.UUID) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return s.settingsRepo.Upsert(ctx, &models.Setting{
		TenantID: tenantID,
		Key:      key,
		Value:    string(data),
		Type:     "json",
	})
}

func (s *SettingsService) toSettingResponse(setting *models.Setting) *models.SettingResponse {
	resp := &models.SettingResponse{
		ID:          setting.ID,
		TenantID:    setting.TenantID,
		Key:         setting.Key,
		Type:        setting.Type,
		Description: setting.Description,
		IsSecret:    setting.IsSecret,
		CreatedAt:   setting.CreatedAt,
		UpdatedAt:   setting.UpdatedAt,
	}

	// Mask secret values
	if setting.IsSecret {
		resp.Value = "********"
	} else {
		resp.Value = setting.Value
	}

	return resp
}
