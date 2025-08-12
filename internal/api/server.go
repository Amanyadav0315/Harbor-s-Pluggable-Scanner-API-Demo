package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
	"github.com/harbor-runtime-scanner/internal/config"
	"github.com/harbor-runtime-scanner/internal/scanner"
	"github.com/harbor-runtime-scanner/pkg/models"
	"github.com/rs/cors"
	"github.com/sirupsen/logrus"
)

// Server represents the HTTP API server
type Server struct {
	scannerService scanner.Service
	config         config.APIConfig
	router         *mux.Router
}

// NewServer creates a new API server instance
func NewServer(scannerService scanner.Service, config config.APIConfig) *Server {
	s := &Server{
		scannerService: scannerService,
		config:         config,
		router:         mux.NewRouter(),
	}

	s.setupRoutes()
	s.setupMiddleware()

	return s
}

// Router returns the HTTP router
func (s *Server) Router() http.Handler {
	return s.router
}

// setupRoutes sets up all API routes
func (s *Server) setupRoutes() {
	// Health check
	s.router.HandleFunc("/health", s.handleHealth).Methods("GET")

	// Scanner metadata
	s.router.HandleFunc("/metadata", s.handleMetadata).Methods("GET")

	// Scan endpoints
	s.router.HandleFunc("/scan", s.handleScan).Methods("POST")
	s.router.HandleFunc("/scan/{scanId}", s.handleGetScan).Methods("GET")

	// Runtime profile endpoints
	s.router.HandleFunc("/profiles", s.handleListProfiles).Methods("GET")
	s.router.HandleFunc("/profiles/{profileId}", s.handleGetProfile).Methods("GET")
	s.router.HandleFunc("/profiles/{profileId}/anomalies", s.handleGetProfileAnomalies).Methods("GET")

	// Workload profile creation
	s.router.HandleFunc("/workloads/{namespace}/{name}/profile", s.handleCreateProfile).Methods("POST")

	// Metrics and monitoring
	s.router.HandleFunc("/metrics", s.handleMetrics).Methods("GET")
}

// setupMiddleware sets up middleware for the server
func (s *Server) setupMiddleware() {
	// CORS middleware
	if s.config.CORS.Enabled {
		corsMiddleware := cors.New(cors.Options{
			AllowedOrigins:   s.config.CORS.AllowedOrigins,
			AllowedMethods:   s.config.CORS.AllowedMethods,
			AllowedHeaders:   s.config.CORS.AllowedHeaders,
			AllowCredentials: true,
		})
		s.router.Use(corsMiddleware.Handler)
	}

	// Request logging middleware
	s.router.Use(s.loggingMiddleware)

	// Authentication middleware
	if s.config.Authentication.Enabled {
		s.router.Use(s.authMiddleware)
	}

	// Request size limiting
	s.router.Use(s.requestSizeMiddleware)
}

// handleHealth handles health check requests
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	health := models.HealthResponse{
		Status:    "healthy",
		Timestamp: time.Now().UTC(),
		Details: map[string]interface{}{
			"scanner": "running",
			"version": "1.0.0",
		},
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(health)
}

// handleMetadata handles scanner metadata requests
func (s *Server) handleMetadata(w http.ResponseWriter, r *http.Request) {
	metadata := models.ScannerMetadata{
		Name:        "Harbor Runtime Behavior Profile Scanner",
		Version:     "1.0.0",
		Description: "Extended Harbor Pluggable Scanner for runtime behavior profiling",
		Capabilities: []string{
			"runtime_behavior_profiling",
			"anomaly_detection",
			"spdx_compliance",
			"kubernetes_integration",
		},
		Vendor:   "Harbor Runtime Scanner Team",
		Homepage: "https://github.com/harbor-runtime-scanner",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(metadata)
}

// handleScan handles scan requests
func (s *Server) handleScan(w http.ResponseWriter, r *http.Request) {
	var scanRequest models.ScanRequest
	if err := json.NewDecoder(r.Body).Decode(&scanRequest); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate scan request
	if err := scanRequest.Validate(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Create scan
	scan, err := s.scannerService.CreateScan(r.Context(), scanRequest)
	if err != nil {
		logrus.Errorf("Failed to create scan: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(scan)
}

// handleGetScan handles get scan requests
func (s *Server) handleGetScan(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	scanID := vars["scanId"]

	scan, err := s.scannerService.GetScan(r.Context(), scanID)
	if err != nil {
		if err == scanner.ErrScanNotFound {
			http.Error(w, "Scan not found", http.StatusNotFound)
			return
		}
		logrus.Errorf("Failed to get scan: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(scan)
}

// handleListProfiles handles list profiles requests
func (s *Server) handleListProfiles(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	namespace := query.Get("namespace")
	workload := query.Get("workload")
	limitStr := query.Get("limit")

	limit := 100 // default limit
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	filters := models.ProfileFilters{
		Namespace: namespace,
		Workload:  workload,
		Limit:     limit,
	}

	profiles, err := s.scannerService.ListProfiles(r.Context(), filters)
	if err != nil {
		logrus.Errorf("Failed to list profiles: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(profiles)
}

// handleGetProfile handles get profile requests
func (s *Server) handleGetProfile(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	profileID := vars["profileId"]

	profile, err := s.scannerService.GetProfile(r.Context(), profileID)
	if err != nil {
		if err == scanner.ErrProfileNotFound {
			http.Error(w, "Profile not found", http.StatusNotFound)
			return
		}
		logrus.Errorf("Failed to get profile: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(profile)
}

// handleGetProfileAnomalies handles get profile anomalies requests
func (s *Server) handleGetProfileAnomalies(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	profileID := vars["profileId"]
	severity := r.URL.Query().Get("severity")

	anomalies, err := s.scannerService.GetProfileAnomalies(r.Context(), profileID, severity)
	if err != nil {
		if err == scanner.ErrProfileNotFound {
			http.Error(w, "Profile not found", http.StatusNotFound)
			return
		}
		logrus.Errorf("Failed to get profile anomalies: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(anomalies)
}

// handleCreateProfile handles profile creation requests
func (s *Server) handleCreateProfile(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	namespace := vars["namespace"]
	name := vars["name"]

	var request models.ProfileCreationRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate request
	if err := request.Validate(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Create profile
	profile, err := s.scannerService.CreateProfile(r.Context(), namespace, name, request)
	if err != nil {
		if err == scanner.ErrProfileAlreadyExists {
			http.Error(w, "Profile already exists", http.StatusConflict)
			return
		}
		logrus.Errorf("Failed to create profile: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(profile)
}

// handleMetrics handles metrics requests
func (s *Server) handleMetrics(w http.ResponseWriter, r *http.Request) {
	metrics, err := s.scannerService.GetMetrics(r.Context())
	if err != nil {
		logrus.Errorf("Failed to get metrics: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(metrics)
}

// loggingMiddleware logs HTTP requests
func (s *Server) loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		duration := time.Since(start)

		logrus.WithFields(logrus.Fields{
			"method":     r.Method,
			"path":       r.URL.Path,
			"remote_addr": r.RemoteAddr,
			"duration":   duration,
			"user_agent": r.UserAgent(),
		}).Info("HTTP request")
	})
}

// authMiddleware handles authentication
func (s *Server) authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Skip auth for health check
		if r.URL.Path == "/health" {
			next.ServeHTTP(w, r)
			return
		}

		// Extract and validate token
		token := s.extractToken(r)
		if token == "" {
			http.Error(w, "Authorization header required", http.StatusUnauthorized)
			return
		}

		// Validate token based on auth type
		if err := s.validateToken(token); err != nil {
			http.Error(w, "Invalid token", http.StatusUnauthorized)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// requestSizeMiddleware limits request size
func (s *Server) requestSizeMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > s.config.MaxRequestSize {
			http.Error(w, "Request too large", http.StatusRequestEntityTooLarge)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// extractToken extracts the token from the request
func (s *Server) extractToken(r *http.Request) string {
	// Check Authorization header
	if auth := r.Header.Get("Authorization"); auth != "" {
		if len(auth) > 7 && auth[:7] == "Bearer " {
			return auth[7:]
		}
	}

	// Check query parameter
	if token := r.URL.Query().Get("token"); token != "" {
		return token
	}

	return ""
}

// validateToken validates the authentication token
func (s *Server) validateToken(token string) error {
	// TODO: Implement token validation based on auth type
	// For now, just check if token exists
	if token == "" {
		return fmt.Errorf("empty token")
	}
	return nil
} 