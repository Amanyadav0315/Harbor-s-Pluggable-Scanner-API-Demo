package models

import (
	"fmt"
	"time"
)

// HealthResponse represents the health check response
type HealthResponse struct {
	Status    string                 `json:"status"`
	Timestamp time.Time              `json:"timestamp"`
	Details   map[string]interface{} `json:"details,omitempty"`
}

// ScannerMetadata represents scanner metadata
type ScannerMetadata struct {
	Name         string   `json:"name"`
	Version      string   `json:"version"`
	Description  string   `json:"description"`
	Capabilities []string `json:"capabilities"`
	Vendor       string   `json:"vendor"`
	Homepage     string   `json:"homepage"`
}

// ScanRequest represents a scan request
type ScanRequest struct {
	Artifact  Artifact   `json:"artifact"`
	Registry  Registry   `json:"registry"`
	Options   *ScanOptions `json:"options,omitempty"`
}

// Validate validates the scan request
func (r *ScanRequest) Validate() error {
	if r.Artifact.Repository == "" {
		return fmt.Errorf("artifact repository is required")
	}
	if r.Artifact.Digest == "" {
		return fmt.Errorf("artifact digest is required")
	}
	if r.Registry.URL == "" {
		return fmt.Errorf("registry URL is required")
	}
	return nil
}

// ScanResponse represents a scan response
type ScanResponse struct {
	ID        string      `json:"id"`
	Status    string      `json:"status"`
	Artifact  Artifact    `json:"artifact"`
	Results   *ScanResults `json:"results,omitempty"`
	CreatedAt time.Time   `json:"created_at"`
	UpdatedAt time.Time   `json:"updated_at"`
}

// Artifact represents a container artifact
type Artifact struct {
	Repository string `json:"repository"`
	Digest     string `json:"digest"`
	Tag        string `json:"tag"`
	MimeType   string `json:"mime_type,omitempty"`
}

// Registry represents a container registry
type Registry struct {
	URL      string `json:"url"`
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`
}

// ScanOptions represents scan options
type ScanOptions struct {
	Timeout             *time.Duration `json:"timeout,omitempty"`
	Depth               *int           `json:"depth,omitempty"`
	IncludeDependencies *bool          `json:"include_dependencies,omitempty"`
}

// ScanResults represents scan results
type ScanResults struct {
	Vulnerabilities  []Vulnerability  `json:"vulnerabilities,omitempty"`
	RuntimeBehavior  *RuntimeBehavior `json:"runtime_behavior,omitempty"`
	Compliance       *Compliance      `json:"compliance,omitempty"`
}

// Vulnerability represents a security vulnerability
type Vulnerability struct {
	ID          string `json:"id"`
	Severity    string `json:"severity"`
	Description string `json:"description"`
	CVEID       string `json:"cve_id,omitempty"`
}

// RuntimeBehavior represents runtime behavior patterns
type RuntimeBehavior struct {
	ProcessCreation   []string `json:"process_creation,omitempty"`
	NetworkConnections []string `json:"network_connections,omitempty"`
	FileAccess        []string `json:"file_access,omitempty"`
	SystemCalls       []string `json:"system_calls,omitempty"`
}

// Compliance represents compliance check results
type Compliance struct {
	Standards []string               `json:"standards"`
	Results   map[string]interface{} `json:"results"`
	Score     float64                `json:"score"`
}

// RuntimeProfile represents a runtime behavior profile
type RuntimeProfile struct {
	ID           string      `json:"id"`
	Namespace    string      `json:"namespace"`
	WorkloadName string      `json:"workload_name"`
	WorkloadType string      `json:"workload_type,omitempty"`
	ProfileData  ProfileData `json:"profile_data"`
	Status       string      `json:"status"`
	CreatedAt    time.Time   `json:"created_at"`
	UpdatedAt    time.Time   `json:"updated_at"`
	Metadata     map[string]interface{} `json:"metadata,omitempty"`
}

// ProfileData represents SPDX-compliant profile data
type ProfileData struct {
	SPDXVersion  string           `json:"spdx_version"`
	DocumentName string           `json:"document_name"`
	Packages     []SPDXPackage    `json:"packages"`
	Relationships []SPDXRelationship `json:"relationships,omitempty"`
}

// SPDXPackage represents an SPDX package
type SPDXPackage struct {
	SPDXID       string        `json:"spdx_id"`
	Name         string        `json:"name"`
	VersionInfo  string        `json:"version_info"`
	Description  string        `json:"description,omitempty"`
	ExternalRefs []ExternalRef `json:"external_refs,omitempty"`
}

// SPDXRelationship represents an SPDX relationship
type SPDXRelationship struct {
	SPDXElementID      string `json:"spdx_element_id"`
	RelationshipType   string `json:"relationship_type"`
	RelatedSPDXElement string `json:"related_spdx_element"`
}

// ExternalRef represents an external reference
type ExternalRef struct {
	ReferenceType   string `json:"reference_type"`
	ReferenceLocator string `json:"reference_locator"`
	Comment         string `json:"comment,omitempty"`
}

// Anomaly represents a detected anomaly
type Anomaly struct {
	ID          string                 `json:"id"`
	ProfileID   string                 `json:"profile_id"`
	Severity    string                 `json:"severity"`
	Description string                 `json:"description"`
	Details     map[string]interface{} `json:"details,omitempty"`
	DetectedAt  time.Time              `json:"detected_at"`
	ResolvedAt  *time.Time             `json:"resolved_at,omitempty"`
}

// ProfileCreationRequest represents a profile creation request
type ProfileCreationRequest struct {
	WorkloadType string                 `json:"workload_type"`
	ProfileData  ProfileData            `json:"profile_data"`
	Metadata     map[string]interface{} `json:"metadata,omitempty"`
}

// Validate validates the profile creation request
func (r *ProfileCreationRequest) Validate() error {
	if r.WorkloadType == "" {
		return fmt.Errorf("workload type is required")
	}
	if r.ProfileData.SPDXVersion == "" {
		return fmt.Errorf("SPDX version is required")
	}
	if r.ProfileData.DocumentName == "" {
		return fmt.Errorf("document name is required")
	}
	if len(r.ProfileData.Packages) == 0 {
		return fmt.Errorf("at least one package is required")
	}
	return nil
}

// ProfileFilters represents profile list filters
type ProfileFilters struct {
	Namespace string `json:"namespace,omitempty"`
	Workload  string `json:"workload,omitempty"`
	Limit     int    `json:"limit,omitempty"`
}

// Metrics represents application metrics
type Metrics struct {
	TotalScans        int64     `json:"total_scans"`
	ActiveScans       int64     `json:"active_scans"`
	CompletedScans    int64     `json:"completed_scans"`
	FailedScans       int64     `json:"failed_scans"`
	TotalProfiles     int64     `json:"total_profiles"`
	ActiveProfiles    int64     `json:"active_profiles"`
	TotalAnomalies    int64     `json:"total_anomalies"`
	CriticalAnomalies int64     `json:"critical_anomalies"`
	LastScanAt        time.Time `json:"last_scan_at"`
	Uptime            string    `json:"uptime"`
}

// WorkloadInfo represents Kubernetes workload information
type WorkloadInfo struct {
	Namespace    string            `json:"namespace"`
	Name         string            `json:"name"`
	Type         string            `json:"type"`
	Labels       map[string]string `json:"labels,omitempty"`
	Annotations  map[string]string `json:"annotations,omitempty"`
	Replicas     int32             `json:"replicas,omitempty"`
	Image        string            `json:"image,omitempty"`
	CreatedAt    time.Time         `json:"created_at"`
	LastModified time.Time         `json:"last_modified"`
}

// NodeMetrics represents node-level metrics from Kubescape
type NodeMetrics struct {
	NodeName      string                 `json:"node_name"`
	ClusterID     string                 `json:"cluster_id"`
	Timestamp     time.Time              `json:"timestamp"`
	ProcessCount  int64                  `json:"process_count"`
	NetworkStats  map[string]interface{} `json:"network_stats,omitempty"`
	FileStats     map[string]interface{} `json:"file_stats,omitempty"`
	SystemStats   map[string]interface{} `json:"system_stats,omitempty"`
	SecurityScore float64                `json:"security_score"`
}

// ScanStatus represents the status of a scan
type ScanStatus string

const (
	ScanStatusPending   ScanStatus = "pending"
	ScanStatusRunning   ScanStatus = "running"
	ScanStatusCompleted ScanStatus = "completed"
	ScanStatusFailed    ScanStatus = "failed"
)

// ProfileStatus represents the status of a profile
type ProfileStatus string

const (
	ProfileStatusActive     ProfileStatus = "active"
	ProfileStatusInactive   ProfileStatus = "inactive"
	ProfileStatusDeprecated ProfileStatus = "deprecated"
)

// AnomalySeverity represents the severity of an anomaly
type AnomalySeverity string

const (
	AnomalySeverityLow      AnomalySeverity = "low"
	AnomalySeverityMedium   AnomalySeverity = "medium"
	AnomalySeverityHigh     AnomalySeverity = "high"
	AnomalySeverityCritical AnomalySeverity = "critical"
)

// WorkloadType represents the type of Kubernetes workload
type WorkloadType string

const (
	WorkloadTypeDeployment  WorkloadType = "deployment"
	WorkloadTypeStatefulSet WorkloadType = "statefulset"
	WorkloadTypeDaemonSet   WorkloadType = "daemonset"
	WorkloadTypeJob         WorkloadType = "job"
	WorkloadTypeCronJob     WorkloadType = "cronjob"
) 