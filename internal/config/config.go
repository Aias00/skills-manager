package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/viper"
)

// Config represents the application configuration
type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
	Skills   SkillsConfig   `mapstructure:"skills"`
	API      APIConfig      `mapstructure:"api"`
	Logging  LoggingConfig  `mapstructure:"logging"`
	CORS     CORSConfig     `mapstructure:"cors"`
}

// APIConfig represents API authentication configuration
type APIConfig struct {
	Key string `mapstructure:"key"`
}

// ServerConfig represents server configuration
type ServerConfig struct {
	Host string `mapstructure:"host"`
	Port int    `mapstructure:"port"`
	Mode string `mapstructure:"mode"` // debug, release, test
}

// DatabaseConfig represents database configuration
type DatabaseConfig struct {
	Path string `mapstructure:"path"`
}

// SkillsConfig represents skills directory configuration
type SkillsConfig struct {
	Directories  []string          `mapstructure:"directories"`
	AgentTypes   []AgentTypeConfig `mapstructure:"agent_types"`
}

// AgentTypeConfig represents configuration for an agent type
type AgentTypeConfig struct {
	Name     string `mapstructure:"name"`
	Enabled  bool   `mapstructure:"enabled"`
	Priority int    `mapstructure:"priority"`
}

// GetEnabledAgentTypes returns list of enabled agent type names
func (c *SkillsConfig) GetEnabledAgentTypes() []string {
	var enabled []string
	for _, at := range c.AgentTypes {
		if at.Enabled {
			enabled = append(enabled, at.Name)
		}
	}
	return enabled
}

// GetAgentTypePriority returns priority for an agent type, default to 999 if not found
func (c *SkillsConfig) GetAgentTypePriority(agentType string) int {
	for _, at := range c.AgentTypes {
		if at.Name == agentType {
			return at.Priority
		}
	}
	return 999
}

// LoggingConfig represents logging configuration
type LoggingConfig struct {
	Level  string `mapstructure:"level"`  // debug, info, warn, error
	Format string `mapstructure:"format"` // json, text
	Output string `mapstructure:"output"` // stdout, stderr, or file path
}

// CORSConfig represents CORS configuration
type CORSConfig struct {
	AllowedOrigins []string `mapstructure:"allowed_origins"`
}

// LoadConfig loads configuration from file and environment variables
func LoadConfig(configPath string) (*Config, error) {
	cfg := &Config{}

	// Set defaults
	setDefaults(cfg)

	// Read config file if provided
	if configPath != "" {
		viper.SetConfigFile(configPath)
	} else {
		// Look for config in current directory and home directory
		viper.SetConfigName("config")
		viper.SetConfigType("yaml")
		viper.AddConfigPath(".")
		viper.AddConfigPath("$HOME/.openclaw/skills-manager")
		viper.AddConfigPath("/etc/skills-manager")
	}

	// Enable environment variable override with SM_ prefix
	viper.SetEnvPrefix("SM")
	viper.AutomaticEnv()

	// Read config file
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("failed to read config file: %w", err)
		}
		// Config file not found, use defaults
	}

	// Unmarshal config
	if err := viper.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	// Post-process configuration
	if err := processConfig(cfg); err != nil {
		return nil, fmt.Errorf("failed to process config: %w", err)
	}

	return cfg, nil
}

// setDefaults sets default configuration values
func setDefaults(cfg *Config) {
	cfg.Server = ServerConfig{
		Host: "0.0.0.0",
		Port: 8765,
		Mode: "debug",
	}

	cfg.Database = DatabaseConfig{
		Path: "./skills.db",
	}

	cfg.Skills = SkillsConfig{
		Directories: []string{
			"/opt/homebrew/lib/node_modules/openclaw/skills",
			"~/.agents/skills",
			"~/.openclaw/workspace/skills",
		},
		AgentTypes: []AgentTypeConfig{
			{Name: "codex", Enabled: true, Priority: 1},
			{Name: "claude", Enabled: true, Priority: 2},
			{Name: "gemini", Enabled: false, Priority: 3},
			{Name: "generic", Enabled: true, Priority: 99},
		},
	}

	cfg.API = APIConfig{
		Key: "",
	}

	cfg.Logging = LoggingConfig{
		Level:  "info",
		Format: "json",
		Output: "stdout",
	}

	cfg.CORS = CORSConfig{
		AllowedOrigins: []string{"http://localhost:8765", "http://127.0.0.1:8765"},
	}
}

// processConfig processes and validates configuration
func processConfig(cfg *Config) error {
	// Expand database path
	cfg.Database.Path = expandPath(cfg.Database.Path)

	// Expand skills directory paths before returning config
	cfg.Skills.Directories = ExpandPaths(cfg.Skills.Directories)

	// Expand logging output path
	cfg.Logging.Output = expandPath(cfg.Logging.Output)

	return nil
}

// ExpandPaths expands "~" prefixes and normalizes paths to absolute paths.
func ExpandPaths(paths []string) []string {
	expanded := make([]string, 0, len(paths))
	for _, p := range paths {
		expanded = append(expanded, expandPath(p))
	}
	return expanded
}

func expandPath(path string) string {
	homeDir, homeErr := os.UserHomeDir()
	if homeErr == nil {
		if path == "~" {
			path = homeDir
		} else if strings.HasPrefix(path, "~/") {
			path = filepath.Join(homeDir, path[2:])
		}
	}

	if absPath, err := filepath.Abs(path); err == nil {
		return absPath
	}
	return path
}

// GetServerAddr returns the server address string
func (c *Config) GetServerAddr() string {
	return fmt.Sprintf("%s:%d", c.Server.Host, c.Server.Port)
}

// IsDebug returns true if server is in debug mode
func (c *Config) IsDebug() bool {
	return c.Server.Mode == "debug"
}