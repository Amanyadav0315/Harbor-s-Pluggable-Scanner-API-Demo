package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/harbor-runtime-scanner/internal/api"
	"github.com/harbor-runtime-scanner/internal/config"
	"github.com/harbor-runtime-scanner/internal/kubescape"
	"github.com/harbor-runtime-scanner/internal/scanner"
	"github.com/harbor-runtime-scanner/internal/storage"
	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

var (
	configFile string
	logLevel   string
	port       int
)

func main() {
	rootCmd := &cobra.Command{
		Use:   "harbor-runtime-scanner",
		Short: "Harbor Runtime Behavior Profile Scanner",
		Long: `A Harbor Pluggable Scanner adapter that integrates with Kubescape 
node-agent to provide runtime behavior profiling and anomaly detection.`,
		RunE: run,
	}

	rootCmd.Flags().StringVarP(&configFile, "config", "c", "config.yaml", "Path to configuration file")
	rootCmd.Flags().StringVarP(&logLevel, "log-level", "l", "info", "Log level (debug, info, warn, error)")
	rootCmd.Flags().IntVarP(&port, "port", "p", 8080, "Port to listen on")

	if err := rootCmd.Execute(); err != nil {
		log.Fatal(err)
	}
}

func run(cmd *cobra.Command, args []string) error {
	// Configure logging
	level, err := logrus.ParseLevel(logLevel)
	if err != nil {
		return fmt.Errorf("invalid log level: %w", err)
	}
	logrus.SetLevel(level)
	logrus.SetFormatter(&logrus.JSONFormatter{})

	logrus.Info("Starting Harbor Runtime Behavior Profile Scanner")

	// Load configuration
	cfg, err := config.Load(configFile)
	if err != nil {
		return fmt.Errorf("failed to load configuration: %w", err)
	}

	// Initialize storage
	storage, err := storage.NewPostgreSQLStorage(cfg.Database)
	if err != nil {
		return fmt.Errorf("failed to initialize storage: %w", err)
	}
	defer storage.Close()

	// Initialize Kubescape client
	kubescapeClient, err := kubescape.NewClient(cfg.Kubescape)
	if err != nil {
		return fmt.Errorf("failed to initialize Kubescape client: %w", err)
	}

	// Initialize scanner service
	scannerService := scanner.NewService(storage, kubescapeClient, cfg.Scanner)

	// Initialize API server
	apiServer := api.NewServer(scannerService, cfg.API)

	// Create HTTP server
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", port),
		Handler:      apiServer.Router(),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		logrus.Infof("Starting server on port %d", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logrus.Errorf("Server error: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logrus.Info("Shutting down server...")

	// Create a deadline for server shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Attempt graceful shutdown
	if err := srv.Shutdown(ctx); err != nil {
		logrus.Errorf("Server forced to shutdown: %v", err)
	}

	logrus.Info("Server exited")
	return nil
} 