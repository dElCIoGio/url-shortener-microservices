package config

import (
	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type Environment string

const (
	Prod Environment = "PROD"
	Test Environment = "TEST"
	Dev  Environment = "DEV"
)

type Config struct {
	Env     Environment `env:"URL_SHORTENER_SERVICE_ENV"`
	Port    string      `env:"URL_SHORTENER_SERVICE_PORT"`
	BaseURL string      `env:"URL_SHORTENER_SERVICE_BASE_URL"`
}

func GetConfig() (Config, error) {
	_ = godotenv.Load()

	cfg, err := env.ParseAs[Config]()
	if err != nil {
		return Config{}, err
	}

	return cfg, nil
}
