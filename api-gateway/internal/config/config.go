package config

import (
	"fmt"
	"os"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Env      string `env:"ENV" env-default:"local"`
	HTTP     HTTPConfig
	Metrics  MetricsConfig
	Log      LogConfig
	Tracing  TracingConfig
	JWT      JWTConfig
	Redis    RedisConfig
	Services ServicesConfig
}

type RedisConfig struct {
	Enabled  bool   `env:"REDIS_ENABLED" env-default:"false"`
	Addr     string `env:"REDIS_ADDR" env-default:"redis:6379"`
	Password string `env:"REDIS_PASSWORD" env-default:""`
	AuthRPS  int    `env:"RATE_LIMIT_AUTH_RPS" env-default:"5"`
	APIRPS   int    `env:"RATE_LIMIT_API_RPS" env-default:"20"`
}

type HTTPConfig struct {
	Port         string        `env:"HTTP_PORT" env-default:":8080"`
	ReadTimeout  time.Duration `env:"HTTP_READ_TIMEOUT" env-default:"5s"`
	WriteTimeout time.Duration `env:"HTTP_WRITE_TIMEOUT" env-default:"10s"`
	IdleTimeout  time.Duration `env:"HTTP_IDLE_TIMEOUT" env-default:"60s"`
}

type MetricsConfig struct {
	Port string `env:"METRICS_PORT" env-default:":9090"`
}

type LogConfig struct {
	Level  string `env:"LOG_LEVEL" env-default:"info"`
	Format string `env:"LOG_FORMAT" env-default:"json"`
}

type TracingConfig struct {
	Enabled    bool    `env:"OTEL_ENABLED" env-default:"false"`
	Endpoint   string  `env:"OTEL_EXPORTER_OTLP_ENDPOINT" env-default:"tempo:4317"`
	SampleRate float64 `env:"OTEL_SAMPLE_RATE" env-default:"1.0"`
}

type JWTConfig struct {
	JWKSURL  string        `env:"SECURITY_JWT_JWKS_URI" env-default:"http://user-service:8081/.well-known/jwks.json"`
	CacheTTL time.Duration `env:"JWT_JWKS_CACHE_TTL" env-default:"5m"`
}

type ServicesConfig struct {
	UserHTTPURL string `env:"USER_SERVICE_HTTP_URL" env-default:"http://user-service:8081"`
	Product     GRPCServiceConfig
	Order       GRPCServiceConfig
	Payment     GRPCServiceConfig
}

type GRPCServiceConfig struct {
	ProductAddr    string        `env:"PRODUCT_SERVICE_GRPC_ADDR" env-default:"product-service:50051"`
	ProductTimeout time.Duration `env:"PRODUCT_SERVICE_TIMEOUT" env-default:"5s"`
	PaymentAddr    string        `env:"PAYMENT_SERVICE_GRPC_ADDR" env-default:"payment-service:50052"`
	PaymentTimeout time.Duration `env:"PAYMENT_SERVICE_TIMEOUT" env-default:"5s"`
	OrderAddr      string        `env:"ORDER_SERVICE_GRPC_ADDR" env-default:"order-service:50053"`
	OrderTimeout   time.Duration `env:"ORDER_SERVICE_TIMEOUT" env-default:"10s"`
}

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

func MustLoad() *Config {
	cfg, err := Load()
	if err != nil {
		panic(fmt.Sprintf("config error: %s", err))
	}
	return cfg
}
