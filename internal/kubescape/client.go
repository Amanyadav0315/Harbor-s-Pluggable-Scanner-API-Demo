package kubescape

import (
	"context"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/harbor-runtime-scanner/internal/config"
	"github.com/harbor-runtime-scanner/pkg/models"
	"github.com/sirupsen/logrus"
)

// Client represents a Kubescape client
type Client interface {
	GetRuntimeBehavior(ctx context.Context, artifactDigest string) (*models.RuntimeBehavior, error)
	GetNodeMetrics(ctx context.Context, nodeName string) (*models.NodeMetrics, error)
	GetClusterInfo(ctx context.Context) (*ClusterInfo, error)
	DeployNodeAgent(ctx context.Context, namespace string) error
	RemoveNodeAgent(ctx context.Context, namespace string) error
}

// client implements the Kubescape client interface
type client struct {
	config     config.KubescapeConfig
	httpClient *http.Client
	baseURL    string
}

// ClusterInfo represents cluster information
type ClusterInfo struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Version     string    `json:"version"`
	NodeCount   int       `json:"node_count"`
	LastSync    time.Time `json:"last_sync"`
	Status      string    `json:"status"`
}

// NewClient creates a new Kubescape client
func NewClient(config config.KubescapeConfig) (Client, error) {
	if !config.Enabled {
		return &noopClient{}, nil
	}

	if config.APIEndpoint == "" {
		return nil, fmt.Errorf("Kubescape API endpoint is required")
	}

	httpClient := &http.Client{
		Timeout: config.ScanTimeout,
		Transport: &http.Transport{
			MaxIdleConns:        10,
			IdleConnTimeout:     30 * time.Second,
			DisableCompression:  true,
		},
	}

	return &client{
		config:     config,
		httpClient: httpClient,
		baseURL:    config.APIEndpoint,
	}, nil
}

// GetRuntimeBehavior retrieves runtime behavior data for an artifact
func (c *client) GetRuntimeBehavior(ctx context.Context, artifactDigest string) (*models.RuntimeBehavior, error) {
	url := fmt.Sprintf("%s/api/v1/runtime/behavior/%s", c.baseURL, artifactDigest)
	
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add authentication headers
	if c.config.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.config.Token)
	}

	// Add cluster ID header
	if c.config.ClusterID != "" {
		req.Header.Set("X-Cluster-ID", c.config.ClusterID)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var behavior models.RuntimeBehavior
	if err := json.NewDecoder(resp.Body).Decode(&behavior); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	logrus.WithField("artifact_digest", artifactDigest[:12]).Debug("Retrieved runtime behavior data")
	return &behavior, nil
}

// GetNodeMetrics retrieves node-level metrics from Kubescape
func (c *client) GetNodeMetrics(ctx context.Context, nodeName string) (*models.NodeMetrics, error) {
	url := fmt.Sprintf("%s/api/v1/nodes/%s/metrics", c.baseURL, nodeName)
	
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add authentication headers
	if c.config.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.config.Token)
	}

	// Add cluster ID header
	if c.config.ClusterID != "" {
		req.Header.Set("X-Cluster-ID", c.config.ClusterID)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var metrics models.NodeMetrics
	if err := json.NewDecoder(resp.Body).Decode(&metrics); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	logrus.WithField("node_name", nodeName).Debug("Retrieved node metrics")
	return &metrics, nil
}

// GetClusterInfo retrieves cluster information
func (c *client) GetClusterInfo(ctx context.Context) (*ClusterInfo, error) {
	url := fmt.Sprintf("%s/api/v1/cluster/info", c.baseURL)
	
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add authentication headers
	if c.config.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.config.Token)
	}

	// Add cluster ID header
	if c.config.ClusterID != "" {
		req.Header.Set("X-Cluster-ID", c.config.ClusterID)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var clusterInfo ClusterInfo
	if err := json.NewDecoder(resp.Body).Decode(&clusterInfo); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	logrus.Debug("Retrieved cluster information")
	return &clusterInfo, nil
}

// DeployNodeAgent deploys a Kubescape node agent to the specified namespace
func (c *client) DeployNodeAgent(ctx context.Context, namespace string) error {
	url := fmt.Sprintf("%s/api/v1/agents/deploy", c.baseURL)
	
	payload := map[string]interface{}{
		"namespace": namespace,
		"image":     c.config.NodeAgentConfig.Image,
		"tag":       c.config.NodeAgentConfig.Tag,
		"pull_policy": c.config.NodeAgentConfig.PullPolicy,
		"resources": c.config.NodeAgentConfig.Resources,
	}

	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonPayload))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	// Add authentication headers
	if c.config.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.config.Token)
	}

	// Add cluster ID header
	if c.config.ClusterID != "" {
		req.Header.Set("X-Cluster-ID", c.config.ClusterID)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	logrus.WithField("namespace", namespace).Info("Deployed Kubescape node agent")
	return nil
}

// RemoveNodeAgent removes a Kubescape node agent from the specified namespace
func (c *client) RemoveNodeAgent(ctx context.Context, namespace string) error {
	url := fmt.Sprintf("%s/api/v1/agents/remove", c.baseURL)
	
	payload := map[string]interface{}{
		"namespace": namespace,
	}

	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonPayload))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	// Add authentication headers
	if c.config.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.config.Token)
	}

	// Add cluster ID header
	if c.config.ClusterID != "" {
		req.Header.Set("X-Cluster-ID", c.config.ClusterID)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	logrus.WithField("namespace", namespace).Info("Removed Kubescape node agent")
	return nil
}

// noopClient implements a no-op client for when Kubescape is disabled
type noopClient struct{}

func (c *noopClient) GetRuntimeBehavior(ctx context.Context, artifactDigest string) (*models.RuntimeBehavior, error) {
	logrus.Debug("Kubescape disabled, returning empty runtime behavior")
	return &models.RuntimeBehavior{}, nil
}

func (c *noopClient) GetNodeMetrics(ctx context.Context, nodeName string) (*models.NodeMetrics, error) {
	logrus.Debug("Kubescape disabled, returning empty node metrics")
	return &models.NodeMetrics{}, nil
}

func (c *noopClient) GetClusterInfo(ctx context.Context) (*ClusterInfo, error) {
	logrus.Debug("Kubescape disabled, returning empty cluster info")
	return &ClusterInfo{}, nil
}

func (c *noopClient) DeployNodeAgent(ctx context.Context, namespace string) error {
	logrus.Debug("Kubescape disabled, skipping node agent deployment")
	return nil
}

func (c *noopClient) RemoveNodeAgent(ctx context.Context, namespace string) error {
	logrus.Debug("Kubescape disabled, skipping node agent removal")
	return nil
} 