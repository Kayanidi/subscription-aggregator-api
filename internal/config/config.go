package config

import (
	"github.com/caarlos0/env/v10"
)

// Config — структура для загрузки переменных окружения
type Config struct {
	Env  string `env:"ENV" envDefault:"local"`
	Port int    `env:"SERVER_PORT" envDefault:"8080"`

	DBHost     string `env:"DB_HOST" envDefault:"localhost"`
	DBPort     string `env:"DB_PORT" envDefault:"5432"`
	DBUser     string `env:"DB_USER" envDefault:"user"`
	DBPassword string `env:"DB_PASSWORD" envDefault:"password"`
	DBName     string `env:"DB_NAME" envDefault:"subscriptions_db"`
}

// Load — загружает конфиг из env
func Load() (*Config, error) {
	var cfg Config
	if err := env.Parse(&cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
