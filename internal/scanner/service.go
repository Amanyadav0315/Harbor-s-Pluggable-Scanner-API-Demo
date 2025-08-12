package scanner

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/harbor-runtime-scanner/internal/config"
	"github.com/harbor-runtime-scanner/internal/kubescape"
	"github.com/harbor-runtime-scanner/internal/storage"
	"github.com/harbor-runtime-scanner/pkg/models"
	"github.com/sirupsen/logrus"
)

// Service represents the scanner service
type Service struct {
	storage          storage.Storage
	kubescapeClient  kubescape.Client
	config           config.ScannerConfig
	activeScans      map[string]*models.ScanResponse
	scanMutex        sync.RWMutex
	scanQueue        chan *models.ScanRequest
	workerPool       chan struct{}
}

// NewService creates a new scanner service instance
func NewService(storage storage.Storage, kubescapeClient kubescape.Client, config config.ScannerConfig) *Service {
	s := &Service{
		storage:         storage,
		kubescapeClient: kubescapeClient,
		config:          config,
		activeScans:     make(map[string]*models.ScanResponse),
		scanQueue:       make(chan *models.ScanRequest, config.MaxConcurrentScans*2),
		workerPool:      make(chan struct{}, config.MaxConcurrentScans),
	}

	// Start scan workers
	s.startScanWorkers()

	return s
}

// CreateScan creates a new scan
func (s *Service) CreateScan(ctx context.Context, request models.ScanRequest) (*models.ScanResponse, error) {
	// Generate scan ID
	scanID := uuid.New().String()

	// Create scan response
	scan := &models.ScanResponse{
		ID:        scanID,
		Status:    string(models.ScanStatusPending),
		Artifact:  request.Artifact,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	// Store scan in database
	if err := s.storage.CreateScan(ctx, scan); err != nil {
		return nil, fmt.Errorf("failed to store scan: %w", err)
	}

	// Add to active scans
	s.scanMutex.Lock()
	s.activeScans[scanID] = scan
	s.scanMutex.Unlock()

	// Queue scan for processing
	select {
	case s.scanQueue <- &request:
		logrus.WithField("scan_id", scanID).Info("Scan queued for processing")
	default:
		logrus.WithField("scan_id", scanID).Warn("Scan queue full, scan will be processed later")
	}

	return scan, nil
}

// GetScan retrieves a scan by ID
func (s *Service) GetScan(ctx context.Context, scanID string) (*models.ScanResponse, error) {
	// Check active scans first
	s.scanMutex.RLock()
	if scan, exists := s.activeScans[scanID]; exists {
		s.scanMutex.RUnlock()
		return scan, nil
	}
	s.scanMutex.RUnlock()

	// Check database
	scan, err := s.storage.GetScan(ctx, scanID)
	if err != nil {
		return nil, err
	}

	return scan, nil
}

// CreateProfile creates a new runtime behavior profile
func (s *Service) CreateProfile(ctx context.Context, namespace, name string, request models.ProfileCreationRequest) (*models.RuntimeProfile, error) {
	// Check if profile already exists
	existingProfile, err := s.storage.GetProfileByWorkload(ctx, namespace, name)
	if err == nil && existingProfile != nil {
		return nil, ErrProfileAlreadyExists
	}

	// Generate profile ID
	profileID := uuid.New().String()

	// Create profile
	profile := &models.RuntimeProfile{
		ID:           profileID,
		Namespace:    namespace,
		WorkloadName: name,
		WorkloadType: request.WorkloadType,
		ProfileData:  request.ProfileData,
		Status:       string(models.ProfileStatusActive),
		CreatedAt:    time.Now().UTC(),
		UpdatedAt:    time.Now().UTC(),
		Metadata:     request.Metadata,
	}

	// Store profile in database
	if err := s.storage.CreateProfile(ctx, profile); err != nil {
		return nil, fmt.Errorf("failed to store profile: %w", err)
	}

	logrus.WithFields(logrus.Fields{
		"profile_id": profileID,
		"namespace":  namespace,
		"workload":   name,
	}).Info("Runtime behavior profile created")

	return profile, nil
}

// GetProfile retrieves a profile by ID
func (s *Service) GetProfile(ctx context.Context, profileID string) (*models.RuntimeProfile, error) {
	profile, err := s.storage.GetProfile(ctx, profileID)
	if err != nil {
		return nil, err
	}

	return profile, nil
}

// ListProfiles lists runtime behavior profiles with filters
func (s *Service) ListProfiles(ctx context.Context, filters models.ProfileFilters) ([]*models.RuntimeProfile, error) {
	profiles, err := s.storage.ListProfiles(ctx, filters)
	if err != nil {
		return nil, fmt.Errorf("failed to list profiles: %w", err)
	}

	return profiles, nil
}

// GetProfileAnomalies retrieves anomalies for a specific profile
func (s *Service) GetProfileAnomalies(ctx context.Context, profileID, severity string) ([]*models.Anomaly, error) {
	// Verify profile exists
	profile, err := s.storage.GetProfile(ctx, profileID)
	if err != nil {
		return nil, err
	}

	// Get anomalies from database
	anomalies, err := s.storage.GetProfileAnomalies(ctx, profileID, severity)
	if err != nil {
		return nil, fmt.Errorf("failed to get profile anomalies: %w", err)
	}

	// If no anomalies found, perform real-time anomaly detection
	if len(anomalies) == 0 {
		anomalies, err = s.detectAnomalies(ctx, profile)
		if err != nil {
			logrus.WithError(err).Warn("Failed to perform real-time anomaly detection")
		}
	}

	return anomalies, nil
}

// GetMetrics retrieves application metrics
func (s *Service) GetMetrics(ctx context.Context) (*models.Metrics, error) {
	metrics, err := s.storage.GetMetrics(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get metrics: %w", err)
	}

	// Add active scan count
	s.scanMutex.RLock()
	metrics.ActiveScans = int64(len(s.activeScans))
	s.scanMutex.RUnlock()

	return metrics, nil
}

// startScanWorkers starts the scan worker pool
func (s *Service) startScanWorkers() {
	for i := 0; i < s.config.MaxConcurrentScans; i++ {
		go s.scanWorker()
	}
}

// scanWorker processes scans from the queue
func (s *Service) scanWorker() {
	for request := range s.scanQueue {
		// Acquire worker slot
		s.workerPool <- struct{}{}

		// Process scan
		go func(req *models.ScanRequest) {
			defer func() { <-s.workerPool }()
			s.processScan(context.Background(), req)
		}(request)
	}
}

// processScan processes a single scan
func (s *Service) processScan(ctx context.Context, request *models.ScanRequest) {
	// Find the scan in active scans
	var scanID string
	s.scanMutex.RLock()
	for id, scan := range s.activeScans {
		if scan.Artifact.Digest == request.Artifact.Digest {
			scanID = id
			break
		}
	}
	s.scanMutex.RUnlock()

	if scanID == "" {
		logrus.Warn("Scan not found in active scans")
		return
	}

	// Update scan status to running
	s.updateScanStatus(scanID, models.ScanStatusRunning)

	// Create context with timeout
	ctx, cancel := context.WithTimeout(ctx, s.config.ScanTimeout)
	defer cancel()

	// Perform scan
	results, err := s.performScan(ctx, request)
	if err != nil {
		logrus.WithError(err).WithField("scan_id", scanID).Error("Scan failed")
		s.updateScanStatus(scanID, models.ScanStatusFailed)
		return
	}

	// Update scan with results
	s.updateScanResults(scanID, results)

	// Update scan status to completed
	s.updateScanStatus(scanID, models.ScanStatusCompleted)

	logrus.WithField("scan_id", scanID).Info("Scan completed successfully")
}

// performScan performs the actual scan using Kubescape
func (s *Service) performScan(ctx context.Context, request *models.ScanRequest) (*models.ScanResults, error) {
	// Get runtime behavior data from Kubescape
	runtimeBehavior, err := s.kubescapeClient.GetRuntimeBehavior(ctx, request.Artifact.Digest)
	if err != nil {
		return nil, fmt.Errorf("failed to get runtime behavior: %w", err)
	}

	// Generate SPDX-compliant profile
	profileData, err := s.generateSPDXProfile(ctx, request, runtimeBehavior)
	if err != nil {
		return nil, fmt.Errorf("failed to generate SPDX profile: %w", err)
	}

	// Create or update runtime profile
	profile, err := s.createOrUpdateProfile(ctx, request, profileData)
	if err != nil {
		logrus.WithError(err).Warn("Failed to create/update runtime profile")
	}

	// Detect anomalies
	anomalies, err := s.detectAnomalies(ctx, profile)
	if err != nil {
		logrus.WithError(err).Warn("Failed to detect anomalies")
	}

	// Build scan results
	results := &models.ScanResults{
		RuntimeBehavior: runtimeBehavior,
		Compliance: &models.Compliance{
			Standards: []string{"SPDX-2.3", "Kubernetes-Security"},
			Results:   make(map[string]interface{}),
			Score:     0.85, // TODO: Calculate actual score
		},
	}

	// Add vulnerabilities if any
	if len(anomalies) > 0 {
		var vulnerabilities []models.Vulnerability
		for _, anomaly := range anomalies {
			vuln := models.Vulnerability{
				ID:          anomaly.ID,
				Severity:    anomaly.Severity,
				Description: anomaly.Description,
			}
			vulnerabilities = append(vulnerabilities, vuln)
		}
		results.Vulnerabilities = vulnerabilities
	}

	return results, nil
}

// generateSPDXProfile generates an SPDX-compliant profile from runtime behavior data
func (s *Service) generateSPDXProfile(ctx context.Context, request *models.ScanRequest, runtimeBehavior *models.RuntimeBehavior) (*models.ProfileData, error) {
	// Create SPDX packages from runtime behavior
	var packages []models.SPDXPackage

	// Add process creation patterns
	if len(runtimeBehavior.ProcessCreation) > 0 {
		processPkg := models.SPDXPackage{
			SPDXID:      "SPDXRef-ProcessPatterns",
			Name:        "Process Creation Patterns",
			VersionInfo: "1.0",
			Description: "Runtime process creation behavior patterns",
		}
		packages = append(packages, processPkg)
	}

	// Add network connection patterns
	if len(runtimeBehavior.NetworkConnections) > 0 {
		networkPkg := models.SPDXPackage{
			SPDXID:      "SPDXRef-NetworkPatterns",
			Name:        "Network Connection Patterns",
			VersionInfo: "1.0",
			Description: "Runtime network connection behavior patterns",
		}
		packages = append(packages, networkPkg)
	}

	// Add file access patterns
	if len(runtimeBehavior.FileAccess) > 0 {
		filePkg := models.SPDXPackage{
			SPDXID:      "SPDXRef-FileAccessPatterns",
			Name:        "File Access Patterns",
			VersionInfo: "1.0",
			Description: "Runtime file access behavior patterns",
		}
		packages = append(packages, filePkg)
	}

	// Add system call patterns
	if len(runtimeBehavior.SystemCalls) > 0 {
		syscallPkg := models.SPDXPackage{
			SPDXID:      "SPDXRef-SystemCallPatterns",
			Name:        "System Call Patterns",
			VersionInfo: "1.0",
			Description: "Runtime system call behavior patterns",
		}
		packages = append(packages, syscallPkg)
	}

	profileData := &models.ProfileData{
		SPDXVersion:  s.config.SPDXVersion,
		DocumentName: fmt.Sprintf("Runtime-Profile-%s", request.Artifact.Digest[:12]),
		Packages:     packages,
	}

	return profileData, nil
}

// createOrUpdateProfile creates or updates a runtime profile
func (s *Service) createOrUpdateProfile(ctx context.Context, request *models.ScanRequest, profileData *models.ProfileData) (*models.RuntimeProfile, error) {
	// Extract namespace and workload name from artifact
	// This is a simplified approach - in practice, you'd need to map artifacts to workloads
	namespace := "default"
	workloadName := request.Artifact.Repository

	// Check if profile exists
	existingProfile, err := s.storage.GetProfileByWorkload(ctx, namespace, workloadName)
	if err == nil && existingProfile != nil {
		// Update existing profile
		existingProfile.ProfileData = *profileData
		existingProfile.UpdatedAt = time.Now().UTC()

		if err := s.storage.UpdateProfile(ctx, existingProfile); err != nil {
			return nil, fmt.Errorf("failed to update profile: %w", err)
		}

		return existingProfile, nil
	}

	// Create new profile
	profileRequest := models.ProfileCreationRequest{
		WorkloadType: "deployment", // Default type
		ProfileData:  *profileData,
	}

	return s.CreateProfile(ctx, namespace, workloadName, profileRequest)
}

// detectAnomalies detects anomalies in runtime behavior
func (s *Service) detectAnomalies(ctx context.Context, profile *models.RuntimeProfile) ([]*models.Anomaly, error) {
	if profile == nil {
		return nil, nil
	}

	// Get current runtime behavior from Kubescape
	currentBehavior, err := s.kubescapeClient.GetRuntimeBehavior(ctx, profile.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get current runtime behavior: %w", err)
	}

	// Compare with baseline profile
	anomalies := s.compareBehavior(profile.ProfileData, currentBehavior)

	// Store anomalies in database
	for _, anomaly := range anomalies {
		if err := s.storage.CreateAnomaly(ctx, anomaly); err != nil {
			logrus.WithError(err).Warn("Failed to store anomaly")
		}
	}

	return anomalies, nil
}

// compareBehavior compares current behavior with baseline profile
func (s *Service) compareBehavior(baseline models.ProfileData, current *models.RuntimeBehavior) []*models.Anomaly {
	var anomalies []*models.Anomaly

	// This is a simplified comparison - in practice, you'd implement more sophisticated
	// anomaly detection algorithms (e.g., statistical analysis, machine learning)

	// Example: Check for unexpected process creation
	if current != nil && len(current.ProcessCreation) > 0 {
		// TODO: Implement actual comparison logic
		anomaly := &models.Anomaly{
			ID:          uuid.New().String(),
			ProfileID:   baseline.DocumentName, // Using document name as profile ID for now
			Severity:    string(models.AnomalySeverityMedium),
			Description: "Unexpected process creation patterns detected",
			DetectedAt:  time.Now().UTC(),
		}
		anomalies = append(anomalies, anomaly)
	}

	return anomalies
}

// updateScanStatus updates the status of a scan
func (s *Service) updateScanStatus(scanID string, status models.ScanStatus) {
	s.scanMutex.Lock()
	defer s.scanMutex.Unlock()

	if scan, exists := s.activeScans[scanID]; exists {
		scan.Status = string(status)
		scan.UpdatedAt = time.Now().UTC()

		// Update in database
		if err := s.storage.UpdateScan(context.Background(), scan); err != nil {
			logrus.WithError(err).WithField("scan_id", scanID).Error("Failed to update scan status in database")
		}

		// Remove from active scans if completed or failed
		if status == models.ScanStatusCompleted || status == models.ScanStatusFailed {
			delete(s.activeScans, scanID)
		}
	}
}

// updateScanResults updates the results of a scan
func (s *Service) updateScanResults(scanID string, results *models.ScanResults) {
	s.scanMutex.Lock()
	defer s.scanMutex.Unlock()

	if scan, exists := s.activeScans[scanID]; exists {
		scan.Results = results
		scan.UpdatedAt = time.Now().UTC()

		// Update in database
		if err := s.storage.UpdateScan(context.Background(), scan); err != nil {
			logrus.WithError(err).WithField("scan_id", scanID).Error("Failed to update scan results in database")
		}
	}
} 