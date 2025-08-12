package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/harbor-runtime-scanner/internal/config"
	"github.com/harbor-runtime-scanner/pkg/models"
	_ "github.com/lib/pq"
	"github.com/sirupsen/logrus"
)

// PostgreSQLStorage implements the Storage interface using PostgreSQL
type PostgreSQLStorage struct {
	db *sql.DB
}

// NewPostgreSQLStorage creates a new PostgreSQL storage instance
func NewPostgreSQLStorage(config config.DatabaseConfig) (*PostgreSQLStorage, error) {
	// Build connection string
	connStr := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		config.Host, config.Port, config.Username, config.Password, config.Database, config.SSLMode)

	// Open database connection
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to open database connection: %w", err)
	}

	// Configure connection pool
	db.SetMaxOpenConns(config.MaxConnections)
	db.SetMaxIdleConns(config.MaxConnections / 2)
	db.SetConnMaxLifetime(config.ConnectionTimeout)

	// Test connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// Initialize database schema
	if err := initializeSchema(db); err != nil {
		return nil, fmt.Errorf("failed to initialize database schema: %w", err)
	}

	logrus.Info("PostgreSQL storage initialized successfully")
	return &PostgreSQLStorage{db: db}, nil
}

// Close closes the database connection
func (s *PostgreSQLStorage) Close() error {
	return s.db.Close()
}

// CreateScan creates a new scan record
func (s *PostgreSQLStorage) CreateScan(ctx context.Context, scan *models.ScanResponse) error {
	query := `
		INSERT INTO scans (id, status, artifact_repository, artifact_digest, artifact_tag, 
		                  artifact_mime_type, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	_, err := s.db.ExecContext(ctx, query,
		scan.ID,
		scan.Status,
		scan.Artifact.Repository,
		scan.Artifact.Digest,
		scan.Artifact.Tag,
		scan.Artifact.MimeType,
		scan.CreatedAt,
		scan.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create scan: %w", err)
	}

	return nil
}

// GetScan retrieves a scan by ID
func (s *PostgreSQLStorage) GetScan(ctx context.Context, scanID string) (*models.ScanResponse, error) {
	query := `
		SELECT id, status, artifact_repository, artifact_digest, artifact_tag, 
		       artifact_mime_type, created_at, updated_at
		FROM scans
		WHERE id = $1
	`

	var scan models.ScanResponse
	err := s.db.QueryRowContext(ctx, query, scanID).Scan(
		&scan.ID,
		&scan.Status,
		&scan.Artifact.Repository,
		&scan.Artifact.Digest,
		&scan.Artifact.Tag,
		&scan.Artifact.MimeType,
		&scan.CreatedAt,
		&scan.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrScanNotFound
		}
		return nil, fmt.Errorf("failed to get scan: %w", err)
	}

	return &scan, nil
}

// UpdateScan updates an existing scan record
func (s *PostgreSQLStorage) UpdateScan(ctx context.Context, scan *models.ScanResponse) error {
	query := `
		UPDATE scans
		SET status = $2, updated_at = $3
		WHERE id = $1
	`

	result, err := s.db.ExecContext(ctx, query, scan.ID, scan.Status, scan.UpdatedAt)
	if err != nil {
		return fmt.Errorf("failed to update scan: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return ErrScanNotFound
	}

	return nil
}

// CreateProfile creates a new runtime behavior profile
func (s *PostgreSQLStorage) CreateProfile(ctx context.Context, profile *models.RuntimeProfile) error {
	// Start transaction
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Insert profile
	profileQuery := `
		INSERT INTO runtime_profiles (id, namespace, workload_name, workload_type, status, 
		                             created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	_, err = tx.ExecContext(ctx, profileQuery,
		profile.ID,
		profile.Namespace,
		profile.WorkloadName,
		profile.WorkloadType,
		profile.Status,
		profile.CreatedAt,
		profile.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create profile: %w", err)
	}

	// Insert profile data
	profileDataQuery := `
		INSERT INTO profile_data (profile_id, spdx_version, document_name, profile_data)
		VALUES ($1, $2, $3, $4)
	`

	profileDataJSON, err := json.Marshal(profile.ProfileData)
	if err != nil {
		return fmt.Errorf("failed to marshal profile data: %w", err)
	}

	_, err = tx.ExecContext(ctx, profileDataQuery,
		profile.ID,
		profile.ProfileData.SPDXVersion,
		profile.ProfileData.DocumentName,
		profileDataJSON,
	)

	if err != nil {
		return fmt.Errorf("failed to create profile data: %w", err)
	}

	// Insert metadata if present
	if profile.Metadata != nil {
		metadataQuery := `
			INSERT INTO profile_metadata (profile_id, metadata_key, metadata_value)
			VALUES ($1, $2, $3)
		`

		for key, value := range profile.Metadata {
			valueJSON, err := json.Marshal(value)
			if err != nil {
				logrus.WithError(err).Warn("Failed to marshal metadata value")
				continue
			}

			_, err = tx.ExecContext(ctx, metadataQuery, profile.ID, key, valueJSON)
			if err != nil {
				logrus.WithError(err).Warn("Failed to insert metadata")
			}
		}
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// GetProfile retrieves a profile by ID
func (s *PostgreSQLStorage) GetProfile(ctx context.Context, profileID string) (*models.RuntimeProfile, error) {
	query := `
		SELECT p.id, p.namespace, p.workload_name, p.workload_type, p.status, 
		       p.created_at, p.updated_at,
		       pd.spdx_version, pd.document_name, pd.profile_data
		FROM runtime_profiles p
		JOIN profile_data pd ON p.id = pd.profile_id
		WHERE p.id = $1
	`

	var profile models.RuntimeProfile
	var profileDataJSON []byte

	err := s.db.QueryRowContext(ctx, query, profileID).Scan(
		&profile.ID,
		&profile.Namespace,
		&profile.WorkloadName,
		&profile.WorkloadType,
		&profile.Status,
		&profile.CreatedAt,
		&profile.UpdatedAt,
		&profile.ProfileData.SPDXVersion,
		&profile.ProfileData.DocumentName,
		&profileDataJSON,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrProfileNotFound
		}
		return nil, fmt.Errorf("failed to get profile: %w", err)
	}

	// Unmarshal profile data
	if err := json.Unmarshal(profileDataJSON, &profile.ProfileData); err != nil {
		return nil, fmt.Errorf("failed to unmarshal profile data: %w", err)
	}

	// Load metadata
	metadata, err := s.getProfileMetadata(ctx, profileID)
	if err != nil {
		logrus.WithError(err).Warn("Failed to load profile metadata")
	}
	profile.Metadata = metadata

	return &profile, nil
}

// GetProfileByWorkload retrieves a profile by namespace and workload name
func (s *PostgreSQLStorage) GetProfileByWorkload(ctx context.Context, namespace, workloadName string) (*models.RuntimeProfile, error) {
	query := `
		SELECT p.id, p.namespace, p.workload_name, p.workload_type, p.status, 
		       p.created_at, p.updated_at,
		       pd.spdx_version, pd.document_name, pd.profile_data
		FROM runtime_profiles p
		JOIN profile_data pd ON p.id = pd.profile_id
		WHERE p.namespace = $1 AND p.workload_name = $2
	`

	var profile models.RuntimeProfile
	var profileDataJSON []byte

	err := s.db.QueryRowContext(ctx, query, namespace, workloadName).Scan(
		&profile.ID,
		&profile.Namespace,
		&profile.WorkloadName,
		&profile.WorkloadType,
		&profile.Status,
		&profile.CreatedAt,
		&profile.UpdatedAt,
		&profile.ProfileData.SPDXVersion,
		&profile.ProfileData.DocumentName,
		&profileDataJSON,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get profile by workload: %w", err)
	}

	// Unmarshal profile data
	if err := json.Unmarshal(profileDataJSON, &profile.ProfileData); err != nil {
		return nil, fmt.Errorf("failed to unmarshal profile data: %w", err)
	}

	// Load metadata
	metadata, err := s.getProfileMetadata(ctx, profile.ID)
	if err != nil {
		logrus.WithError(err).Warn("Failed to load profile metadata")
	}
	profile.Metadata = metadata

	return &profile, nil
}

// ListProfiles lists runtime behavior profiles with filters
func (s *PostgreSQLStorage) ListProfiles(ctx context.Context, filters models.ProfileFilters) ([]*models.RuntimeProfile, error) {
	query := `
		SELECT p.id, p.namespace, p.workload_name, p.workload_type, p.status, 
		       p.created_at, p.updated_at,
		       pd.spdx_version, pd.document_name, pd.profile_data
		FROM runtime_profiles p
		JOIN profile_data pd ON p.id = pd.profile_id
		WHERE 1=1
	`
	args := []interface{}{}
	argIndex := 1

	if filters.Namespace != "" {
		query += fmt.Sprintf(" AND p.namespace = $%d", argIndex)
		args = append(args, filters.Namespace)
		argIndex++
	}

	if filters.Workload != "" {
		query += fmt.Sprintf(" AND p.workload_name = $%d", argIndex)
		args = append(args, filters.Workload)
		argIndex++
	}

	query += " ORDER BY p.created_at DESC"

	if filters.Limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", argIndex)
		args = append(args, filters.Limit)
	}

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query profiles: %w", err)
	}
	defer rows.Close()

	var profiles []*models.RuntimeProfile
	for rows.Next() {
		var profile models.RuntimeProfile
		var profileDataJSON []byte

		err := rows.Scan(
			&profile.ID,
			&profile.Namespace,
			&profile.WorkloadName,
			&profile.WorkloadType,
			&profile.Status,
			&profile.CreatedAt,
			&profile.UpdatedAt,
			&profile.ProfileData.SPDXVersion,
			&profile.ProfileData.DocumentName,
			&profileDataJSON,
		)

		if err != nil {
			logrus.WithError(err).Warn("Failed to scan profile row")
			continue
		}

		// Unmarshal profile data
		if err := json.Unmarshal(profileDataJSON, &profile.ProfileData); err != nil {
			logrus.WithError(err).Warn("Failed to unmarshal profile data")
			continue
		}

		// Load metadata
		metadata, err := s.getProfileMetadata(ctx, profile.ID)
		if err != nil {
			logrus.WithError(err).Warn("Failed to load profile metadata")
		}
		profile.Metadata = metadata

		profiles = append(profiles, &profile)
	}

	return profiles, nil
}

// UpdateProfile updates an existing profile
func (s *PostgreSQLStorage) UpdateProfile(ctx context.Context, profile *models.RuntimeProfile) error {
	// Start transaction
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Update profile
	profileQuery := `
		UPDATE runtime_profiles
		SET workload_type = $2, status = $3, updated_at = $4
		WHERE id = $1
	`

	result, err := tx.ExecContext(ctx, profileQuery,
		profile.ID,
		profile.WorkloadType,
		profile.Status,
		profile.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to update profile: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return ErrProfileNotFound
	}

	// Update profile data
	profileDataQuery := `
		UPDATE profile_data
		SET spdx_version = $2, document_name = $3, profile_data = $4
		WHERE profile_id = $1
	`

	profileDataJSON, err := json.Marshal(profile.ProfileData)
	if err != nil {
		return fmt.Errorf("failed to marshal profile data: %w", err)
	}

	_, err = tx.ExecContext(ctx, profileDataQuery,
		profile.ID,
		profile.ProfileData.SPDXVersion,
		profile.ProfileData.DocumentName,
		profileDataJSON,
	)

	if err != nil {
		return fmt.Errorf("failed to update profile data: %w", err)
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// CreateAnomaly creates a new anomaly record
func (s *PostgreSQLStorage) CreateAnomaly(ctx context.Context, anomaly *models.Anomaly) error {
	query := `
		INSERT INTO anomalies (id, profile_id, severity, description, details, detected_at, resolved_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	detailsJSON, err := json.Marshal(anomaly.Details)
	if err != nil {
		return fmt.Errorf("failed to marshal anomaly details: %w", err)
	}

	_, err = s.db.ExecContext(ctx, query,
		anomaly.ID,
		anomaly.ProfileID,
		anomaly.Severity,
		anomaly.Description,
		detailsJSON,
		anomaly.DetectedAt,
		anomaly.ResolvedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create anomaly: %w", err)
	}

	return nil
}

// GetProfileAnomalies retrieves anomalies for a specific profile
func (s *PostgreSQLStorage) GetProfileAnomalies(ctx context.Context, profileID, severity string) ([]*models.Anomaly, error) {
	query := `
		SELECT id, profile_id, severity, description, details, detected_at, resolved_at
		FROM anomalies
		WHERE profile_id = $1
	`
	args := []interface{}{profileID}

	if severity != "" {
		query += " AND severity = $2"
		args = append(args, severity)
	}

	query += " ORDER BY detected_at DESC"

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query anomalies: %w", err)
	}
	defer rows.Close()

	var anomalies []*models.Anomaly
	for rows.Next() {
		var anomaly models.Anomaly
		var detailsJSON []byte

		err := rows.Scan(
			&anomaly.ID,
			&anomaly.ProfileID,
			&anomaly.Severity,
			&anomaly.Description,
			&detailsJSON,
			&anomaly.DetectedAt,
			&anomaly.ResolvedAt,
		)

		if err != nil {
			logrus.WithError(err).Warn("Failed to scan anomaly row")
			continue
		}

		// Unmarshal details
		if len(detailsJSON) > 0 {
			if err := json.Unmarshal(detailsJSON, &anomaly.Details); err != nil {
				logrus.WithError(err).Warn("Failed to unmarshal anomaly details")
			}
		}

		anomalies = append(anomalies, &anomaly)
	}

	return anomalies, nil
}

// GetMetrics retrieves application metrics
func (s *PostgreSQLStorage) GetMetrics(ctx context.Context) (*models.Metrics, error) {
	metrics := &models.Metrics{}

	// Get scan metrics
	scanQuery := `
		SELECT 
			COUNT(*) as total_scans,
			COUNT(CASE WHEN status = 'completed' THEN 1 END) as completed_scans,
			COUNT(CASE WHEN status = 'failed' THEN 1 END) as failed_scans,
			MAX(created_at) as last_scan_at
		FROM scans
	`

	err := s.db.QueryRowContext(ctx, scanQuery).Scan(
		&metrics.TotalScans,
		&metrics.CompletedScans,
		&metrics.FailedScans,
		&metrics.LastScanAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get scan metrics: %w", err)
	}

	// Get profile metrics
	profileQuery := `
		SELECT 
			COUNT(*) as total_profiles,
			COUNT(CASE WHEN status = 'active' THEN 1 END) as active_profiles
		FROM runtime_profiles
	`

	err = s.db.QueryRowContext(ctx, profileQuery).Scan(
		&metrics.TotalProfiles,
		&metrics.ActiveProfiles,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get profile metrics: %w", err)
	}

	// Get anomaly metrics
	anomalyQuery := `
		SELECT 
			COUNT(*) as total_anomalies,
			COUNT(CASE WHEN severity = 'critical' THEN 1 END) as critical_anomalies
		FROM anomalies
	`

	err = s.db.QueryRowContext(ctx, anomalyQuery).Scan(
		&metrics.TotalAnomalies,
		&metrics.CriticalAnomalies,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get anomaly metrics: %w", err)
	}

	// Set uptime (simplified - in practice, you'd track actual uptime)
	metrics.Uptime = "24h" // Placeholder

	return metrics, nil
}

// getProfileMetadata retrieves metadata for a profile
func (s *PostgreSQLStorage) getProfileMetadata(ctx context.Context, profileID string) (map[string]interface{}, error) {
	query := `
		SELECT metadata_key, metadata_value
		FROM profile_metadata
		WHERE profile_id = $1
	`

	rows, err := s.db.QueryContext(ctx, query, profileID)
	if err != nil {
		return nil, fmt.Errorf("failed to query profile metadata: %w", err)
	}
	defer rows.Close()

	metadata := make(map[string]interface{})
	for rows.Next() {
		var key string
		var valueJSON []byte

		err := rows.Scan(&key, &valueJSON)
		if err != nil {
			logrus.WithError(err).Warn("Failed to scan metadata row")
			continue
		}

		var value interface{}
		if err := json.Unmarshal(valueJSON, &value); err != nil {
			logrus.WithError(err).Warn("Failed to unmarshal metadata value")
			continue
		}

		metadata[key] = value
	}

	return metadata, nil
}

// initializeSchema creates the database schema
func initializeSchema(db *sql.DB) error {
	schema := `
		-- Create scans table
		CREATE TABLE IF NOT EXISTS scans (
			id VARCHAR(255) PRIMARY KEY,
			status VARCHAR(50) NOT NULL,
			artifact_repository VARCHAR(500) NOT NULL,
			artifact_digest VARCHAR(255) NOT NULL,
			artifact_tag VARCHAR(255),
			artifact_mime_type VARCHAR(100),
			created_at TIMESTAMP NOT NULL,
			updated_at TIMESTAMP NOT NULL
		);

		-- Create runtime_profiles table
		CREATE TABLE IF NOT EXISTS runtime_profiles (
			id VARCHAR(255) PRIMARY KEY,
			namespace VARCHAR(255) NOT NULL,
			workload_name VARCHAR(255) NOT NULL,
			workload_type VARCHAR(50),
			status VARCHAR(50) NOT NULL,
			created_at TIMESTAMP NOT NULL,
			updated_at TIMESTAMP NOT NULL,
			UNIQUE(namespace, workload_name)
		);

		-- Create profile_data table
		CREATE TABLE IF NOT EXISTS profile_data (
			profile_id VARCHAR(255) PRIMARY KEY REFERENCES runtime_profiles(id) ON DELETE CASCADE,
			spdx_version VARCHAR(50) NOT NULL,
			document_name VARCHAR(500) NOT NULL,
			profile_data JSONB NOT NULL
		);

		-- Create profile_metadata table
		CREATE TABLE IF NOT EXISTS profile_metadata (
			profile_id VARCHAR(255) REFERENCES runtime_profiles(id) ON DELETE CASCADE,
			metadata_key VARCHAR(255) NOT NULL,
			metadata_value JSONB NOT NULL,
			PRIMARY KEY (profile_id, metadata_key)
		);

		-- Create anomalies table
		CREATE TABLE IF NOT EXISTS anomalies (
			id VARCHAR(255) PRIMARY KEY,
			profile_id VARCHAR(255) NOT NULL REFERENCES runtime_profiles(id) ON DELETE CASCADE,
			severity VARCHAR(50) NOT NULL,
			description TEXT NOT NULL,
			details JSONB,
			detected_at TIMESTAMP NOT NULL,
			resolved_at TIMESTAMP
		);

		-- Create indexes
		CREATE INDEX IF NOT EXISTS idx_scans_status ON scans(status);
		CREATE INDEX IF NOT EXISTS idx_scans_created_at ON scans(created_at);
		CREATE INDEX IF NOT EXISTS idx_profiles_namespace ON runtime_profiles(namespace);
		CREATE INDEX IF NOT EXISTS idx_profiles_workload ON runtime_profiles(workload_name);
		CREATE INDEX IF NOT EXISTS idx_profiles_status ON runtime_profiles(status);
		CREATE INDEX IF NOT EXISTS idx_anomalies_profile_id ON anomalies(profile_id);
		CREATE INDEX IF NOT EXISTS idx_anomalies_severity ON anomalies(severity);
		CREATE INDEX IF NOT EXISTS idx_anomalies_detected_at ON anomalies(detected_at);
	`

	_, err := db.Exec(schema)
	return err
} 