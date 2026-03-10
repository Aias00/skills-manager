package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/pflag"
	"github.com/spf13/viper"
	"go.uber.org/zap"

	"skills-manager/internal/api"
	"skills-manager/internal/config"
	"skills-manager/internal/database"
	"skills-manager/internal/scanner"
)

var (
	// Version can be set at build time
	Version = "dev"
	// BuildTime can be set at build time
	BuildTime = "unknown"
)

func main() {
	// Bind command line flags
	pflag.String("config", "", "Path to configuration file")
	pflag.Parse()

	// Bind pflag to viper
	viper.BindPFlags(pflag.CommandLine)

	// Load configuration FIRST
	cfg, err := loadConfig()
	if err != nil {
		// Use fallback logger for config errors only
		fallbackLogger, _ := zap.NewDevelopment()
		fallbackLogger.Fatal("Failed to load configuration", zap.Error(err))
	}

	// Setup logger from config
	logger := setupLogger(cfg)
	defer logger.Sync()

	logger.Info("Starting Skills Manager",
		zap.String("version", Version),
		zap.String("build_time", BuildTime),
	)

	// Initialize database
	db, err := initDatabase(cfg, logger)
	if err != nil {
		logger.Fatal("Failed to initialize database", zap.Error(err))
	}
	logger.Info("Database initialized", zap.String("path", cfg.Database.Path))

	// Initialize scanner
	scan := scanner.NewScanner(db, cfg.Skills.Directories...)
	logger.Info("Scanner initialized",
		zap.Int("directories", len(cfg.Skills.Directories)),
	)

	// Initial scan on startup
	logger.Info("Performing initial skill scan...")
	skillDocs, err := scan.ScanAll()
	if err != nil {
		logger.Warn("Initial scan completed with errors", zap.Error(err))
		// Don't fatal - allow server to start even if scan fails
	}

	// Sync any successfully scanned skills
	if skillDocs != nil && len(skillDocs) > 0 {
		logger.Info("Initial scan completed",
			zap.Int("skills_found", len(skillDocs)),
		)

		if err := scan.SyncToDB(skillDocs); err != nil {
			logger.Error("Failed to sync skills to database", zap.Error(err))
			// Still don't fatal - server can operate with existing DB data
		}
	} else if err != nil {
		logger.Error("Initial scan failed completely", zap.Error(err))
		// Server can still start with existing DB data
	} else {
		logger.Info("Initial scan completed - no skills found")
	}

	// Create router
	router := api.NewRouter(cfg, logger, db, scan)
	logger.Info("Router configured")

	// Create HTTP server
	srv := &http.Server{
		Addr:         cfg.GetServerAddr(),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in goroutine
	go func() {
		logger.Info("Server started",
			zap.String("address", srv.Addr),
			zap.String("mode", cfg.Server.Mode),
		)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Server failed to start", zap.Error(err))
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("Server forced to shutdown", zap.Error(err))
	} else {
		logger.Info("Server stopped gracefully")
	}
}

// loadConfig loads the application configuration
func loadConfig() (*config.Config, error) {
	configPath := viper.GetString("config")
	return config.LoadConfig(configPath)
}

// setupLogger sets up the logger with the configuration
func setupLogger(cfg *config.Config) *zap.Logger {
	var zapConfig zap.Config

	// Choose format
	if cfg.Logging.Format == "json" {
		zapConfig = zap.NewProductionConfig()
	} else {
		zapConfig = zap.NewDevelopmentConfig()
	}

	// Set level
	switch cfg.Logging.Level {
	case "debug":
		zapConfig.Level = zap.NewAtomicLevelAt(zap.DebugLevel)
	case "info":
		zapConfig.Level = zap.NewAtomicLevelAt(zap.InfoLevel)
	case "warn":
		zapConfig.Level = zap.NewAtomicLevelAt(zap.WarnLevel)
	case "error":
		zapConfig.Level = zap.NewAtomicLevelAt(zap.ErrorLevel)
	default:
		zapConfig.Level = zap.NewAtomicLevelAt(zap.InfoLevel)
	}

	// Set output paths
	if cfg.Logging.Output == "stdout" {
		zapConfig.OutputPaths = []string{"stdout"}
		zapConfig.ErrorOutputPaths = []string{"stderr"}
	} else if cfg.Logging.Output == "stderr" {
		zapConfig.OutputPaths = []string{"stderr"}
		zapConfig.ErrorOutputPaths = []string{"stderr"}
	} else {
		zapConfig.OutputPaths = []string{cfg.Logging.Output}
		zapConfig.ErrorOutputPaths = []string{cfg.Logging.Output}
	}

	logger, err := zapConfig.Build()
	if err != nil {
		// Fallback to default logger
		return zap.NewExample()
	}

	return logger
}

// initDatabase initializes the database connection
func initDatabase(cfg *config.Config, logger *zap.Logger) (*database.Database, error) {
	db, err := database.NewDatabase(cfg.Database.Path)
	if err != nil {
		return nil, fmt.Errorf("failed to create database: %w", err)
	}

	// Auto-migrate database schema
	if err := db.Migrate(); err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	return db, nil
}