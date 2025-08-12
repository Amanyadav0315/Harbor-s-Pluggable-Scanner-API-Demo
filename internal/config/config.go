package config

import (
	"fmt"
	"os"
	"time"

	"github.com/spf13/viper"
)

// Config represents the application configuration
type Config struct {
	API        APIConfig        `mapstructure:"api"`
	Database   DatabaseConfig   `mapstructure:"database"`
	Kubescape  KubescapeConfig  `mapstructure:"kubescape"`
	Scanner    ScannerConfig    `mapstructure:"scanner"`
	Logging    LoggingConfig    `mapstructure:"logging"`
	Monitoring MonitoringConfig `mapstructure:"monitoring"`
}

// APIConfig represents API server configuration
type APIConfig struct {
	Host            string        `mapstructure:"host"`
	Port            int           `mapstructure:"port"`
	ReadTimeout     time.Duration `mapstructure:"read_timeout"`
	WriteTimeout    time.Duration `mapstructure:"write_timeout"`
	MaxRequestSize  int64         `mapstructure:"max_request_size"`
	CORS            CORSConfig    `mapstructure:"cors"`
	Authentication  AuthConfig    `mapstructure:"authentication"`
}

// CORSConfig represents CORS configuration
type CORSConfig struct {
	Enabled        bool     `mapstructure:"enabled"`
	AllowedOrigins []string `mapstructure:"allowed_origins"`
	AllowedMethods []string `mapstructure:"allowed_methods"`
	AllowedHeaders []string `mapstructure:"allowed_headers"`
}

// AuthConfig represents authentication configuration
type AuthConfig struct {
	Enabled     bool   `mapstructure:"enabled"`
	Type        string `mapstructure:"type"` // "jwt", "oauth2", "none"
	JWTSecret   string `mapstructure:"jwt_secret"`
	OAuth2URL   string `mapstructure:"oauth2_url"`
	ClientID    string `mapstructure:"client_id"`
	ClientSecret string `mapstructure:"client_secret"`
}

// DatabaseConfig represents database configuration
type DatabaseConfig struct {
	Type          string        `mapstructure:"type"` // "postgresql", "mysql"
	Host          string        `mapstructure:"host"`
	Port          int           `mapstructure:"port"`
	Username      string        `mapstructure:"username"`
	Password      string        `mapstructure:"password"`
	Database      string        `mapstructure:"database"`
	SSLMode       string        `mapstructure:"ssl_mode"`
	MaxConnections int           `mapstructure:"max_connections"`
	ConnectionTimeout time.Duration `mapstructure:"connection_timeout"`
}

// KubescapeConfig represents Kubescape integration configuration
type KubescapeConfig struct {
	Enabled           bool          `mapstructure:"enabled"`
	APIEndpoint       string        `mapstructure:"api_endpoint"`
	Token             string        `mapstructure:"token"`
	ClusterID         string        `mapstructure:"cluster_id"`
	ScanTimeout       time.Duration `mapstructure:"scan_timeout"`
	MaxConcurrentScans int          `mapstructure:"max_concurrent_scans"`
	NodeAgentConfig   NodeAgentConfig `mapstructure:"node_agent"`
}

// NodeAgentConfig represents Kubescape node agent configuration
type NodeAgentConfig struct {
	Enabled     bool   `mapstructure:"enabled"`
	Image       string `mapstructure:"image"`
	Tag         string `mapstructure:"tag"`
	PullPolicy  string `mapstructure:"pull_policy"`
	Resources   ResourceConfig `mapstructure:"resources"`
}

// ResourceConfig represents Kubernetes resource configuration
type ResourceConfig struct {
	CPURequest    string `mapstructure:"cpu_request"`
	CPULimit      string `mapstructure:"cpu_limit"`
	MemoryRequest string `mapstructure:"memory_request"`
	MemoryLimit   string `mapstructure:"memory_limit"`
}

// ScannerConfig represents scanner service configuration
type ScannerConfig struct {
	Enabled              bool          `mapstructure:"enabled"`
	ScanTimeout          time.Duration `mapstructure:"scan_timeout"`
	MaxConcurrentScans   int           `mapstructure:"max_concurrent_scans"`
	ProfileRetentionDays int           `mapstructure:"profile_retention_days"`
	AnomalyThreshold     float64       `mapstructure:"anomaly_threshold"`
	SPDXVersion          string        `mapstructure:"spdx_version"`
}

// LoggingConfig represents logging configuration
type LoggingConfig struct {
	Level      string `mapstructure:"level"`
	Format     string `mapstructure:"format"` // "json", "text"
	Output     string `mapstructure:"output"` // "stdout", "file"
	FilePath   string `mapstructure:"file_path"`
	MaxSize    int    `mapstructure:"max_size"`
	MaxBackups int    `mapstructure:"max_backups"`
	MaxAge     int    `mapstructure:"max_age"`
}

// MonitoringConfig represents monitoring configuration
type MonitoringConfig struct {
	Enabled     bool   `mapstructure:"enabled"`
	MetricsPort int    `mapstructure:"metrics_port"`
	HealthPort  int    `mapstructure:"health_port"`
	Prometheus  bool   `mapstructure:"prometheus"`
}

// Load loads configuration from file and environment variables
func Load(configFile string) (*Config, error) {
	viper.SetConfigFile(configFile)
	viper.SetConfigType("yaml")

	// Set default values
	setDefaults()

	// Read config file
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("failed to read config file: %w", err)
		}
	}

	// Bind environment variables
	bindEnvVars()

	// Create config struct
	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	// Validate configuration
	if err := validateConfig(&config); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return &config, nil
}

// setDefaults sets default configuration values
func setDefaults() {
	viper.SetDefault("api.host", "0.0.0.0")
	viper.SetDefault("api.port", 8080)
	viper.SetDefault("api.read_timeout", "15s")
	viper.SetDefault("api.write_timeout", "15s")
	viper.SetDefault("api.max_request_size", 10485760) // 10MB

	viper.SetDefault("api.cors.enabled", true)
	viper.SetDefault("api.cors.allowed_origins", []string{"*"})
	viper.SetDefault("api.cors.allowed_methods", []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"})
	viper.SetDefault("api.cors.allowed_headers", []string{"*"})

	viper.SetDefault("api.authentication.enabled", false)
	viper.SetDefault("api.authentication.type", "none")

	viper.SetDefault("database.type", "postgresql")
	viper.SetDefault("database.host", "localhost")
	viper.SetDefault("database.port", 5432)
	viper.SetDefault("database.ssl_mode", "disable")
	viper.SetDefault("database.max_connections", 10)
	viper.SetDefault("database.connection_timeout", "30s")

	viper.SetDefault("kubescape.enabled", true)
	viper.SetDefault("kubescape.scan_timeout", "300s")
	viper.SetDefault("kubescape.max_concurrent_scans", 5)
	viper.SetDefault("kubescape.node_agent.enabled", true)
	viper.SetDefault("kubescape.node_agent.image", "kubescape/kubescape")
	viper.SetDefault("kubescape.node_agent.tag", "latest")
	viper.SetDefault("kubescape.node_agent.pull_policy", "IfNotPresent")

	viper.SetDefault("scanner.enabled", true)
	viper.SetDefault("scanner.scan_timeout", "300s")
	viper.SetDefault("scanner.max_concurrent_scans", 10)
	viper.SetDefault("scanner.profile_retention_days", 90)
	viper.SetDefault("scanner.anomaly_threshold", 0.8)
	viper.SetDefault("scanner.spdx_version", "2.3")

	viper.SetDefault("logging.level", "info")
	viper.SetDefault("logging.format", "json")
	viper.SetDefault("logging.output", "stdout")
	viper.SetDefault("logging.max_size", 100)
	viper.SetDefault("logging.max_backups", 3)
	viper.SetDefault("logging.max_age", 28)

	viper.SetDefault("monitoring.enabled", true)
	viper.SetDefault("monitoring.metrics_port", 9090)
	viper.SetDefault("monitoring.health_port", 8081)
	viper.SetDefault("monitoring.prometheus", true)
}

// bindEnvVars binds environment variables to configuration keys
func bindEnvVars() {
	// API
	viper.BindEnv("api.host", "API_HOST")
	viper.BindEnv("api.port", "API_PORT")
	viper.BindEnv("api.authentication.jwt_secret", "JWT_SECRET")

	// Database
	viper.BindEnv("database.host", "DB_HOST")
	viper.BindEnv("database.port", "DB_PORT")
	viper.BindEnv("database.username", "DB_USERNAME")
	viper.BindEnv("database.password", "DB_PASSWORD")
	viper.BindEnv("database.database", "DB_NAME")

	// Kubescape
	viper.BindEnv("kubescape.api_endpoint", "KUBESCAPE_API_ENDPOINT")
	viper.BindEnv("kubescape.token", "KUBESCAPE_TOKEN")
	viper.BindEnv("kubescape.cluster_id", "KUBESCAPE_CLUSTER_ID")

	// Scanner
	viper.BindEnv("scanner.anomaly_threshold", "SCANNER_ANOMALY_THRESHOLD")
	viper.BindEnv("scanner.profile_retention_days", "SCANNER_PROFILE_RETENTION_DAYS")

	// Logging
	viper.BindEnv("logging.level", "LOG_LEVEL")
	viper.BindEnv("logging.format", "LOG_FORMAT")
}

// validateConfig validates the configuration
func validateConfig(config *Config) error {
	if config.API.Port <= 0 || config.API.Port > 65535 {
		return fmt.Errorf("invalid API port: %d", config.API.Port)
	}

	if config.Database.Host == "" {
		return fmt.Errorf("database host is required")
	}

	if config.Database.Port <= 0 || config.Database.Port > 65535 {
		return fmt.Errorf("invalid database port: %d", config.Database.Port)
	}

	if config.Database.Username == "" {
		return fmt.Errorf("database username is required")
	}

	if config.Database.Password == "" {
		return fmt.Errorf("database password is required")
	}

	if config.Database.Database == "" {
		return fmt.Errorf("database name is required")
	}

	if config.Kubescape.Enabled && config.Kubescape.APIEndpoint == "" {
		return fmt.Errorf("Kubescape API endpoint is required when enabled")
	}

	if config.Scanner.ScanTimeout <= 0 {
		return fmt.Errorf("scan timeout must be positive")
	}

	if config.Scanner.MaxConcurrentScans <= 0 {
		return fmt.Errorf("max concurrent scans must be positive")
	}

	if config.Scanner.ProfileRetentionDays <= 0 {
		return fmt.Errorf("profile retention days must be positive")
	}

	if config.Scanner.AnomalyThreshold < 0 || config.Scanner.AnomalyThreshold > 1 {
		return fmt.Errorf("anomaly threshold must be between 0 and 1")
	}

	return nil
}

// GetEnvOrDefault returns environment variable value or default
func GetEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
} 