package config

import (
	"fmt"
	"os"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Env      string `env:"ENV" env-default:"local"`
	GRPC     GRPCConfig
	HTTP     HTTPConfig
	Log      LogConfig
	Tracing  TracingConfig
	Postgres PostgresConfig
	RabbitMQ RabbitMQConfig
	Relay    RelayConfig
	Order    OrderServiceConfig
	Payme    PaymeConfig
	Click    ClickConfig
	Fiscal   FiscalConfig
}

type OrderServiceConfig struct {
	Addr string `env:"ORDER_GRPC_ADDR" env-default:"order-service:50053"`
}

type PaymeConfig struct {
	MerchantID   string `env:"PAYME_MERCHANT_ID" env-default:""`
	Key          string `env:"PAYME_KEY" env-default:""`
	CheckoutURL  string `env:"PAYME_CHECKOUT_URL" env-default:"https://checkout.paycom.uz"`
	AccountField string `env:"PAYME_ACCOUNT_FIELD" env-default:"order_id"`
	ReturnURL    string `env:"PAYME_RETURN_URL" env-default:""`
}

type ClickConfig struct {
	ServiceID      string `env:"CLICK_SERVICE_ID" env-default:""`
	MerchantID     string `env:"CLICK_MERCHANT_ID" env-default:""`
	MerchantUserID string `env:"CLICK_MERCHANT_USER_ID" env-default:""`
	SecretKey      string `env:"CLICK_SECRET_KEY" env-default:""`
	PayURL         string `env:"CLICK_PAY_URL" env-default:"https://my.click.uz/services/pay"`
	APIURL         string `env:"CLICK_API_URL" env-default:"https://api.click.uz/v2/merchant"`
	ReturnURL      string `env:"CLICK_RETURN_URL" env-default:""`
}

type FiscalConfig struct {
	DefaultIKPU string `env:"FISCAL_DEFAULT_IKPU" env-default:""`
	PackageCode string `env:"FISCAL_PACKAGE_CODE" env-default:""`
	VATPercent  int    `env:"FISCAL_VAT_PERCENT" env-default:"0"`
	TIN         string `env:"FISCAL_TIN" env-default:""`
}

type GRPCConfig struct {
	Port string `env:"GRPC_PORT" env-default:":50052"`
}

type HTTPConfig struct {
	Port string `env:"HTTP_PORT" env-default:":9092"`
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

type PostgresConfig struct {
	URL string `env:"DATABASE_URL" env-required:"true"`
}

type RabbitMQConfig struct {
	URL string `env:"RABBITMQ_URL" env-default:"amqp://guest:guest@localhost:5672"`
}

type RelayConfig struct {
	PollInterval  time.Duration `env:"OUTBOX_RELAY_POLL_INTERVAL" env-default:"1s"`
	BatchSize     int           `env:"OUTBOX_RELAY_BATCH_SIZE" env-default:"50"`
	LockDuration  time.Duration `env:"OUTBOX_RELAY_LOCK_DURATION" env-default:"30s"`
	MaxRetries    int           `env:"OUTBOX_RELAY_MAX_RETRIES" env-default:"5"`
	RetentionDays int           `env:"OUTBOX_RELAY_RETENTION_DAYS" env-default:"7"`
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
