package config

import (
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
)

type Config struct {
	Port    string        `env:"PORT"`
	Timeout time.Duration `env:"TIMEOUT"`

	DBUri  string `env:"DB_URI"`
	DBName string `env:"DB_NAME"`
}

func NewConfig() *Config {
	if err := godotenv.Load(); err != nil {
		logrus.Warn("no .env file found or error loading it, fallback to lookup from os")
	}

	cfg := Config{}
	if err := env.Parse(&cfg); err != nil {
		logrus.WithError(err).Panic("failed to parse env")
	}

	return &cfg
}
