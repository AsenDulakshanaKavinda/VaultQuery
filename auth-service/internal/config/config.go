
package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/goccy/go-yaml"
	"github.com/lpernett/godotenv"
)

// Config represents the structure of the YAML configuration file.
type Config struct {
	App string `yaml:"app"`
}

// Settings represents all application environment settings.
type Settings struct {
	// ==========================================
	// APPLICATION
	// ==========================================

	AppName string
	AppEnv  string
	AppHost string
	Port    int

	// ==========================================
	// DATABASE
	// ==========================================

	DBHost            string
	DBPort            int
	DBUser            string
	DBPassword        string
	DBName            string
	DBSSLMode         string
	DBMaxOpenConns    int
	DBMaxIdleConns    int
	DBConnMaxLifetime time.Duration
	DBConnMaxIdleTime time.Duration

	// Keep ConnStr for compatibility with existing database initialization.
	ConnStr string

	// ==========================================
	// JWT ACCESS TOKEN - RS256
	// ==========================================

	JWTIssuer               string
	JWTAccessPrivateKeyPath string
	JWTAccessPublicKeyPath  string
	JWTAccessTokenExpiry    time.Duration

	// ==========================================
	// JWT REFRESH TOKEN - HS256
	// ==========================================

	JWTRefreshSecret       string
	JWTRefreshTokenExpiry  time.Duration

	// ==========================================
	// SMTP
	// ==========================================

	SMTPHost     string
	SMTPPort     int
	SMTPUsername string
	SMTPPassword string
	SMTPFromEmail string
	SMTPFromName  string

	// ==========================================
	// EMAIL VERIFICATION
	// ==========================================

	EmailVerificationTokenExpiry time.Duration
	EmailVerificationURL         string

	// ==========================================
	// PASSWORD RESET
	// ==========================================

	PasswordResetTokenExpiry time.Duration
	PasswordResetURL         string

	// ==========================================
	// SECURITY
	// ==========================================

	BcryptCost int

	// ==========================================
	// RATE LIMITING
	// ==========================================

	RateLimitEnabled  bool
	RateLimitRequests int
	RateLimitWindow   time.Duration

	// ==========================================
	// CORS
	// ==========================================

	CORSAllowedOrigins   []string
	CORSAllowCredentials bool

	// ==========================================
	// LOGGING
	// ==========================================

	LogLevel  string
	LogFormat string
}

// LoadConfig reads and parses the YAML configuration file.
func LoadConfig(filepath string) (*Config, error) {
	content, err := os.ReadFile(filepath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("config file does not exist: %w", err)
		}

		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config

	if err := yaml.Unmarshal(content, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	return &cfg, nil
}

// LoadSettings loads environment variables and creates application settings.
//
// Existing system environment variables take precedence over .env values.
// A missing .env file is allowed for production deployments.
func LoadSettings() (*Settings, error) {
	if err := godotenv.Load(); err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("failed to load .env file: %w", err)
		}
	}

	port, err := getIntEnv("APP_PORT", 8000)
	if err != nil {
		return nil, err
	}

	dbPort, err := getIntEnv("DB_PORT", 5432)
	if err != nil {
		return nil, err
	}

	maxOpen, err := getIntEnv("DB_MAX_OPEN_CONNS", 25)
	if err != nil {
		return nil, err
	}

	maxIdle, err := getIntEnv("DB_MAX_IDLE_CONNS", 10)
	if err != nil {
		return nil, err
	}

	connLifetime, err := getDurationEnv("DB_CONN_MAX_LIFETIME", 5*time.Minute)
	if err != nil {
		return nil, err
	}

	connIdleTime, err := getDurationEnv("DB_CONN_MAX_IDLE_TIME", 5*time.Minute)
	if err != nil {
		return nil, err
	}

	accessExpiry, err := getDurationEnv("JWT_ACCESS_TOKEN_EXPIRY", 15*time.Minute)
	if err != nil {
		return nil, err
	}

	refreshExpiry, err := getDurationEnv("JWT_REFRESH_TOKEN_EXPIRY", 168*time.Hour)
	if err != nil {
		return nil, err
	}

	smtpPort, err := getIntEnv("SMTP_PORT", 587)
	if err != nil {
		return nil, err
	}

	verificationExpiry, err := getDurationEnv(
		"EMAIL_VERIFICATION_TOKEN_EXPIRY",
		15*time.Minute,
	)
	if err != nil {
		return nil, err
	}

	resetExpiry, err := getDurationEnv(
		"PASSWORD_RESET_TOKEN_EXPIRY",
		15*time.Minute,
	)
	if err != nil {
		return nil, err
	}

	bcryptCost, err := getIntEnv("BCRYPT_COST", 12)
	if err != nil {
		return nil, err
	}

	rateLimitRequests, err := getIntEnv("RATE_LIMIT_REQUESTS", 5)
	if err != nil {
		return nil, err
	}

	rateLimitWindow, err := getDurationEnv("RATE_LIMIT_WINDOW", time.Hour)
	if err != nil {
		return nil, err
	}

	rateLimitEnabled, err := getBoolEnv("RATE_LIMIT_ENABLED", true)
	if err != nil {
		return nil, err
	}

	corsCredentials, err := getBoolEnv("CORS_ALLOW_CREDENTIALS", true)
	if err != nil {
		return nil, err
	}

	settings := &Settings{
		// Application
		AppName: getEnvOrDefault("APP_NAME", "auth-service"),
		AppEnv:  getEnvOrDefault("APP_ENV", "development"),
		AppHost: getEnvOrDefault("APP_HOST", "0.0.0.0"),
		Port:    port,

		// Database
		DBHost:            getEnvOrDefault("DB_HOST", "localhost"),
		DBPort:            dbPort,
		DBUser:            getEnvOrDefault("DB_USER", "postgres"),
		DBPassword:        getEnvOrDefault("DB_PASSWORD", "postgrespassword"),
		DBName:             getEnvOrDefault("DB_NAME", "vtl_pipeline"),
		DBSSLMode:         getEnvOrDefault("DB_SSLMODE", "disable"),
		DBMaxOpenConns:    maxOpen,
		DBMaxIdleConns:    maxIdle,
		DBConnMaxLifetime: connLifetime,
		DBConnMaxIdleTime: connIdleTime,

		// JWT access
		JWTIssuer:               getEnvOrDefault("JWT_ISSUER", "auth-service"),
		JWTAccessPrivateKeyPath: getEnvOrDefault("JWT_ACCESS_PRIVATE_KEY_PATH", "keys/private.pem"),
		JWTAccessPublicKeyPath:  getEnvOrDefault("JWT_ACCESS_PUBLIC_KEY_PATH", "keys/public.pem"),
		JWTAccessTokenExpiry:    accessExpiry,

		// JWT refresh
		JWTRefreshSecret:      os.Getenv("JWT_REFRESH_SECRET"),
		JWTRefreshTokenExpiry: refreshExpiry,

		// SMTP
		SMTPHost:      getEnvOrDefault("SMTP_HOST", "localhost"),
		SMTPPort:      smtpPort,
		SMTPUsername:  os.Getenv("SMTP_USERNAME"),
		SMTPPassword:  os.Getenv("SMTP_PASSWORD"),
		SMTPFromEmail: os.Getenv("SMTP_FROM_EMAIL"),
		SMTPFromName:  getEnvOrDefault("SMTP_FROM_NAME", "Auth Service"),

		// Email verification
		EmailVerificationTokenExpiry: verificationExpiry,
		EmailVerificationURL: getEnvOrDefault(
			"EMAIL_VERIFICATION_URL",
			"http://localhost:3000/verify-email",
		),

		// Password reset
		PasswordResetTokenExpiry: resetExpiry,
		PasswordResetURL: getEnvOrDefault(
			"PASSWORD_RESET_URL",
			"http://localhost:3000/reset-password",
		),

		// Security
		BcryptCost: bcryptCost,

		// Rate limiting
		RateLimitEnabled:  rateLimitEnabled,
		RateLimitRequests: rateLimitRequests,
		RateLimitWindow:   rateLimitWindow,

		// CORS
		CORSAllowedOrigins: getCSVEnv(
			"CORS_ALLOWED_ORIGINS",
			"http://localhost:3000,http://localhost:5173",
		),
		CORSAllowCredentials: corsCredentials,

		// Logging
		LogLevel:  getEnvOrDefault("LOG_LEVEL", "debug"),
		LogFormat: getEnvOrDefault("LOG_FORMAT", "json"),
	}

	// Build PostgreSQL connection string.
	settings.ConnStr = buildDatabaseURL(settings)

	// Validate configuration.
	if err := settings.Validate(); err != nil {
		return nil, fmt.Errorf("invalid application configuration: %w", err)
	}

	return settings, nil
}

// Validate checks configuration values.
func (s *Settings) Validate() error {
	if s.Port < 1 || s.Port > 65535 {
		return fmt.Errorf("APP_PORT must be between 1 and 65535")
	}

	if s.DBPort < 1 || s.DBPort > 65535 {
		return fmt.Errorf("DB_PORT must be between 1 and 65535")
	}

	if s.DBHost == "" || s.DBUser == "" || s.DBName == "" {
		return fmt.Errorf("database host, user and name are required")
	}

	if s.DBMaxOpenConns <= 0 {
		return fmt.Errorf("DB_MAX_OPEN_CONNS must be greater than zero")
	}

	if s.DBMaxIdleConns < 0 || s.DBMaxIdleConns > s.DBMaxOpenConns {
		return fmt.Errorf("DB_MAX_IDLE_CONNS must be between 0 and DB_MAX_OPEN_CONNS")
	}

	if s.DBConnMaxLifetime <= 0 || s.DBConnMaxIdleTime <= 0 {
		return fmt.Errorf("database connection durations must be positive")
	}

	if s.JWTIssuer == "" {
		return fmt.Errorf("JWT_ISSUER is required")
	}

	if s.JWTAccessPrivateKeyPath == "" || s.JWTAccessPublicKeyPath == "" {
		return fmt.Errorf("JWT access key paths are required")
	}

	if s.JWTAccessTokenExpiry <= 0 || s.JWTRefreshTokenExpiry <= 0 {
		return fmt.Errorf("JWT token expirations must be positive")
	}

	if s.JWTRefreshSecret == "" {
		return fmt.Errorf("JWT_REFRESH_SECRET is required")
	}

	if s.AppEnv == "production" && len(s.JWTRefreshSecret) < 32 {
		return fmt.Errorf("JWT_REFRESH_SECRET must contain at least 32 characters in production")
	}

	if s.EmailVerificationTokenExpiry <= 0 || s.PasswordResetTokenExpiry <= 0 {
		return fmt.Errorf("verification and reset token expirations must be positive")
	}

	if s.BcryptCost < 4 || s.BcryptCost > 31 {
		return fmt.Errorf("BCRYPT_COST must be between 4 and 31")
	}

	if s.RateLimitEnabled {
		if s.RateLimitRequests <= 0 || s.RateLimitWindow <= 0 {
			return fmt.Errorf("rate limit requests and window must be positive")
		}
	}

	if s.SMTPPort < 1 || s.SMTPPort > 65535 {
		return fmt.Errorf("SMTP_PORT must be between 1 and 65535")
	}

	if s.SMTPFromEmail == "" {
		return fmt.Errorf("SMTP_FROM_EMAIL is required")
	}

	if len(s.CORSAllowedOrigins) == 0 {
		return fmt.Errorf("at least one CORS origin is required")
	}

	return nil
}

// buildDatabaseURL constructs a PostgreSQL URL safely.
func buildDatabaseURL(s *Settings) string {
	u := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(s.DBUser, s.DBPassword),
		Host:   fmt.Sprintf("%s:%d", s.DBHost, s.DBPort),
		Path:   s.DBName,
	}

	query := u.Query()
	query.Set("sslmode", s.DBSSLMode)
	u.RawQuery = query.Encode()

	return u.String()
}

// getEnvOrDefault retrieves an environment variable or returns its fallback.
func getEnvOrDefault(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}

	return fallback
}

// getIntEnv retrieves and parses an integer environment variable.
func getIntEnv(key string, fallback int) (int, error) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback, nil
	}

	result, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("invalid %s value: %w", key, err)
	}

	return result, nil
}

// getBoolEnv retrieves and parses a boolean environment variable.
func getBoolEnv(key string, fallback bool) (bool, error) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback, nil
	}

	result, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("invalid %s value: %w", key, err)
	}

	return result, nil
}

// getDurationEnv retrieves and parses a duration environment variable.
func getDurationEnv(key string, fallback time.Duration) (time.Duration, error) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback, nil
	}

	result, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("invalid %s value: %w", key, err)
	}

	return result, nil
}

// getCSVEnv converts a comma-separated environment variable into a string slice.
func getCSVEnv(key, fallback string) []string {
	value := getEnvOrDefault(key, fallback)

	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))

	for _, part := range parts {
		part = strings.TrimSpace(part)

		if part != "" {
			result = append(result, part)
		}
	}

	return result
}
