package internal

import (
	"sync"

	"github.com/rs/zerolog"
)

type Config struct {
	mu sync.Mutex

	Host            string
	Port            string
	LogLevel        zerolog.Level
	DatabaseURL     string
	TimeoutDuration int
}

func NewConfig() *Config {
	return &Config{
		Host:     "0.0.0.0",
		Port:     "8080",
		LogLevel: zerolog.InfoLevel,
	}
}
