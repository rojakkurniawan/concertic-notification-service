package config

import (
	"fmt"

	"github.com/caarlos0/env/v11"
)

type (
	// Config contains the application's runtime configuration.
	Config struct {
		App      app
		HTTP     http
		Log      log
		RabbitMQ rabbitmq
		SMTP     smtp
		Metrics  metrics
	}

	app struct {
		Name    string `env:"APP_NAME,required"`
		Version string `env:"APP_VERSION,required"`
	}

	http struct {
		Port string `env:"HTTP_PORT" envDefault:"8083"`
	}

	log struct {
		Level string `env:"LOG_LEVEL" envDefault:"info"`
	}

	rabbitmq struct {
		URL string `env:"RABBITMQ_URL,required"`
	}

	smtp struct {
		Host     string `env:"SMTP_HOST" envDefault:"localhost"`
		Port     int    `env:"SMTP_PORT" envDefault:"1025"`
		From     string `env:"SMTP_FROM" envDefault:"noreply@concertic.local"`
		Username string `env:"SMTP_USERNAME"`
		Password string `env:"SMTP_PASSWORD"`
		TLS      bool   `env:"SMTP_TLS" envDefault:"false"`
	}

	metrics struct {
		Enabled bool `env:"METRICS_ENABLED" envDefault:"true"`
	}
)

// NewConfig loads the application's configuration from environment variables.
func NewConfig() (*Config, error) {
	cfg := &Config{}

	if err := env.Parse(cfg); err != nil {
		return nil, fmt.Errorf("config.NewConfig: env.Parse: %w", err)
	}

	return cfg, nil
}
