package storage

import (
	"context"
	"fmt"

	"github.com/harbor-runtime-scanner/pkg/models"
)

// Storage defines the interface for data storage operations
type Storage interface {
	// Scan operations
	CreateScan(ctx context.Context, scan *models.ScanResponse) error
	GetScan(ctx context.Context, scanID string) (*models.ScanResponse, error)
	UpdateScan(ctx context.Context, scan *models.ScanResponse) error

	// Profile operations
	CreateProfile(ctx context.Context, profile *models.RuntimeProfile) error
	GetProfile(ctx context.Context, profileID string) (*models.RuntimeProfile, error)
	GetProfileByWorkload(ctx context.Context, namespace, workloadName string) (*models.RuntimeProfile, error)
	ListProfiles(ctx context.Context, filters models.ProfileFilters) ([]*models.RuntimeProfile, error)
	UpdateProfile(ctx context.Context, profile *models.RuntimeProfile) error

	// Anomaly operations
	CreateAnomaly(ctx context.Context, anomaly *models.Anomaly) error
	GetProfileAnomalies(ctx context.Context, profileID, severity string) ([]*models.Anomaly, error)

	// Metrics operations
	GetMetrics(ctx context.Context) (*models.Metrics, error)

	// Cleanup
	Close() error
}

// Common errors
var (
	ErrScanNotFound      = fmt.Errorf("scan not found")
	ErrProfileNotFound   = fmt.Errorf("profile not found")
	ErrProfileAlreadyExists = fmt.Errorf("profile already exists")
) 