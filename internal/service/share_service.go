package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/minisource/storage/internal/models"
	"github.com/minisource/storage/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

// ShareService handles file sharing business logic
type ShareService struct {
	shareRepo *repository.ShareRepository
	fileRepo  *repository.FileRepository
	baseURL   string
}

// NewShareService creates a new ShareService
func NewShareService(
	shareRepo *repository.ShareRepository,
	fileRepo *repository.FileRepository,
	baseURL string,
) *ShareService {
	return &ShareService{
		shareRepo: shareRepo,
		fileRepo:  fileRepo,
		baseURL:   baseURL,
	}
}

// Create creates a new file share
func (s *ShareService) Create(ctx context.Context, req models.CreateShareRequest) (*models.ShareResponse, error) {
	// Verify file exists
	file, err := s.fileRepo.GetByID(ctx, req.FileID)
	if err != nil {
		return nil, fmt.Errorf("file not found")
	}

	share := &models.FileShare{
		FileID:       req.FileID,
		ExpiresAt:    req.ExpiresAt,
		MaxDownloads: req.MaxDownloads,
		AllowPreview: req.AllowPreview,
		CreatedBy:    req.CreatedBy,
		IsActive:     true,
	}

	// Hash password if provided
	if req.Password != "" {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			return nil, fmt.Errorf("failed to hash password")
		}
		passwordStr := string(hashedPassword)
		share.Password = &passwordStr
	}

	if err := s.shareRepo.Create(ctx, share); err != nil {
		return nil, err
	}

	return s.toShareResponse(share, file.Name), nil
}

// GetByID retrieves a share by ID
func (s *ShareService) GetByID(ctx context.Context, id uuid.UUID) (*models.ShareResponse, error) {
	share, err := s.shareRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return s.toShareResponse(share, share.File.Name), nil
}

// GetByToken retrieves a share by token
func (s *ShareService) GetByToken(ctx context.Context, token string) (*models.ShareResponse, error) {
	share, err := s.shareRepo.GetByToken(ctx, token)
	if err != nil {
		return nil, err
	}

	return s.toShareResponse(share, share.File.Name), nil
}

// ValidateAccess validates access to a shared file
func (s *ShareService) ValidateAccess(ctx context.Context, token, password string) (*models.FileShare, error) {
	share, valid, reason := s.shareRepo.IsValid(ctx, token)
	if !valid {
		return nil, fmt.Errorf("access denied: %s", reason)
	}

	// Verify password if required
	if share.Password != nil {
		if password == "" {
			return nil, fmt.Errorf("password required")
		}
		if err := bcrypt.CompareHashAndPassword([]byte(*share.Password), []byte(password)); err != nil {
			return nil, fmt.Errorf("invalid password")
		}
	}

	return share, nil
}

// Download records a download and returns the file
func (s *ShareService) Download(ctx context.Context, token, password string) (*models.FileShare, error) {
	share, err := s.ValidateAccess(ctx, token, password)
	if err != nil {
		return nil, err
	}

	// Increment download counter
	if err := s.shareRepo.IncrementDownloads(ctx, share.ID); err != nil {
		return nil, err
	}

	return share, nil
}

// GetByFile retrieves all shares for a file
func (s *ShareService) GetByFile(ctx context.Context, fileID uuid.UUID) ([]models.ShareResponse, error) {
	shares, err := s.shareRepo.GetByFile(ctx, fileID)
	if err != nil {
		return nil, err
	}

	file, _ := s.fileRepo.GetByID(ctx, fileID)
	fileName := ""
	if file != nil {
		fileName = file.Name
	}

	responses := make([]models.ShareResponse, len(shares))
	for i, share := range shares {
		responses[i] = *s.toShareResponse(&share, fileName)
	}

	return responses, nil
}

// Deactivate deactivates a share
func (s *ShareService) Deactivate(ctx context.Context, id uuid.UUID) error {
	return s.shareRepo.Deactivate(ctx, id)
}

// Delete deletes a share
func (s *ShareService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.shareRepo.Delete(ctx, id)
}

// ListByCreator lists shares created by a user
func (s *ShareService) ListByCreator(ctx context.Context, createdBy uuid.UUID, page, pageSize int) (*models.PaginatedResponse[models.ShareResponse], error) {
	shares, total, err := s.shareRepo.ListByCreator(ctx, createdBy, page, pageSize)
	if err != nil {
		return nil, err
	}

	responses := make([]models.ShareResponse, len(shares))
	for i, share := range shares {
		fileName := ""
		if share.File != nil {
			fileName = share.File.Name
		}
		responses[i] = *s.toShareResponse(&share, fileName)
	}

	totalPages := int(total) / pageSize
	if int(total)%pageSize > 0 {
		totalPages++
	}

	return &models.PaginatedResponse[models.ShareResponse]{
		Data:       responses,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}, nil
}

// UpdateExpiration updates the expiration of a share
func (s *ShareService) UpdateExpiration(ctx context.Context, id uuid.UUID, expiresAt *time.Time) error {
	share, err := s.shareRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	share.ExpiresAt = expiresAt
	return s.shareRepo.Update(ctx, share)
}

// UpdateMaxDownloads updates the max downloads of a share
func (s *ShareService) UpdateMaxDownloads(ctx context.Context, id uuid.UUID, maxDownloads *int) error {
	share, err := s.shareRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	share.MaxDownloads = maxDownloads
	return s.shareRepo.Update(ctx, share)
}

// CleanupExpired removes expired shares
func (s *ShareService) CleanupExpired(ctx context.Context) (int64, error) {
	return s.shareRepo.CleanupExpired(ctx)
}

func (s *ShareService) toShareResponse(share *models.FileShare, fileName string) *models.ShareResponse {
	return &models.ShareResponse{
		ID:           share.ID,
		FileID:       share.FileID,
		FileName:     fileName,
		Token:        share.Token,
		ShareURL:     fmt.Sprintf("%s/share/%s", s.baseURL, share.Token),
		HasPassword:  share.Password != nil,
		ExpiresAt:    share.ExpiresAt,
		MaxDownloads: share.MaxDownloads,
		Downloads:    share.Downloads,
		AllowPreview: share.AllowPreview,
		IsActive:     share.IsActive,
		CreatedBy:    share.CreatedBy,
		CreatedAt:    share.CreatedAt,
	}
}
