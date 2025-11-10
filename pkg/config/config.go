package config

import (
	"time"

	"github.com/spf13/viper"
)

// Config holds all configuration for the application
type Config struct {
	Server   ServerConfig
	App      AppConfig
	Auth     AuthConfig
	Database DatabaseConfig
}

// ServerConfig holds server-related configuration
type ServerConfig struct {
	Port         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
}

// AppConfig holds application-related configuration
type AppConfig struct {
	Env      string
	LogLevel string
}

// AuthConfig holds authentication-related configuration
type AuthConfig struct {
	JWTSecret     string
	JWTExpiration time.Duration
}

// DatabaseConfig holds database-related configuration
// (for future use when adding a real database)
type DatabaseConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	DBName   string
}

// Load reads configuration from environment variables using Viper
func Load() (*Config, error) {
	// Enable automatic environment variable reading
	viper.AutomaticEnv()

	// Bind common environment variable names (supports both PORT and SERVER_PORT)
	viper.BindEnv("SERVER_PORT", "PORT")
	viper.BindEnv("ENV", "ENV")
	viper.BindEnv("LOG_LEVEL", "LOG_LEVEL")
	viper.BindEnv("JWT_SECRET", "JWT_SECRET")
	viper.BindEnv("JWT_EXPIRATION", "JWT_EXPIRATION")

	// Set defaults
	setDefaults()

	// Server configuration
	serverConfig := ServerConfig{
		Port:         viper.GetString("SERVER_PORT"),
		ReadTimeout:  viper.GetDuration("SERVER_READ_TIMEOUT"),
		WriteTimeout: viper.GetDuration("SERVER_WRITE_TIMEOUT"),
		IdleTimeout:  viper.GetDuration("SERVER_IDLE_TIMEOUT"),
	}

	// App configuration
	appConfig := AppConfig{
		Env:      viper.GetString("ENV"),
		LogLevel: viper.GetString("LOG_LEVEL"), // Empty means use default based on ENV
	}

	// Auth configuration
	authConfig := AuthConfig{
		JWTSecret:     viper.GetString("JWT_SECRET"),
		JWTExpiration: viper.GetDuration("JWT_EXPIRATION"),
	}

	// Database configuration (for future use)
	databaseConfig := DatabaseConfig{
		Host:     viper.GetString("DB_HOST"),
		Port:     viper.GetInt("DB_PORT"),
		User:     viper.GetString("DB_USER"),
		Password: viper.GetString("DB_PASSWORD"),
		DBName:   viper.GetString("DB_NAME"),
	}

	config := &Config{
		Server:   serverConfig,
		App:      appConfig,
		Auth:     authConfig,
		Database: databaseConfig,
	}

	return config, nil
}

// setDefaults sets default values for configuration
func setDefaults() {
	viper.SetDefault("SERVER_PORT", "8080")
	viper.SetDefault("ENV", "development")
	viper.SetDefault("SERVER_READ_TIMEOUT", 15*time.Second)
	viper.SetDefault("SERVER_WRITE_TIMEOUT", 15*time.Second)
	viper.SetDefault("SERVER_IDLE_TIMEOUT", 60*time.Second)
	viper.SetDefault("DB_PORT", 5432)
	viper.SetDefault("JWT_SECRET", "your-secret-key-change-in-production")
	viper.SetDefault("JWT_EXPIRATION", 24*time.Hour)
}

// GetLogLevel returns the log level, using ENV-based default if not set
func (c *Config) GetLogLevel() string {
	if c.App.LogLevel != "" {
		return c.App.LogLevel
	}
	// Default log level based on environment
	if c.App.Env == "production" || c.App.Env == "prod" {
		return "info"
	}
	return "debug"
}
