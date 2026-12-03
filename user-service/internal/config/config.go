package config

import (
	"fmt"
	"os"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

// Config holds all configuration for user-service.
type Config struct {
	Env      string `env:"ENV" env-default:"local"`
	HTTP     HTTPConfig
	Log      LogConfig
	Tracing  TracingConfig
	Postgres PostgresConfig
	JWT      JWTConfig
}

// HTTPConfig configures the HTTP server.
type HTTPConfig struct {
	Port string `env:"HTTP_PORT" env-default:":8081"`
}

// LogConfig configures structured logging.
type LogConfig struct {
	Level  string `env:"LOG_LEVEL" env-default:"info"`
	Format string `env:"LOG_FORMAT" env-default:"json"`
}

// TracingConfig configures OpenTelemetry tracing.
type TracingConfig struct {
	Enabled    bool    `env:"OTEL_ENABLED" env-default:"false"`
	Endpoint   string  `env:"OTEL_EXPORTER_OTLP_ENDPOINT" env-default:"tempo:4317"`
	SampleRate float64 `env:"OTEL_SAMPLE_RATE" env-default:"1.0"`
}

// PostgresConfig configures the PostgreSQL connection string.
type PostgresConfig struct {
	URL string `env:"DATABASE_URL" env-required:"true"`
}

// JWTConfig configures RSA keys and token lifetimes.
type JWTConfig struct {
	PrivateKeyPath string        `env:"JWT_PRIVATE_KEY_PATH" env-required:"true"`
	PublicKeyPath  string        `env:"JWT_PUBLIC_KEY_PATH" env-default:""`
	AccessTTL      time.Duration `env:"JWT_ACCESS_TTL" env-default:"15m"`
}

// Load reads configuration from .env if present, otherwise from environment variables.
func Load() (*Config, error) {
	var cfg Config

	if _, err := os.Stat(".env"); err == nil {
		if err := cleanenv.ReadConfig(".env", &cfg); err != nil {
			return nil, fmt.Errorf("failed to read .env file: %w", err)
		}
		return &cfg, nil
	}

	if err := cleanenv.ReadEnv(&cfg); err != nil {
		return nil, fmt.Errorf("failed to read env variables: %w", err)
	}

	return &cfg, nil
}

// MustLoad loads configuration and panics on error.
func MustLoad() *Config {
	cfg, err := Load()
	if err != nil {
		panic(fmt.Sprintf("config error: %s", err))
	}
	return cfg
}
