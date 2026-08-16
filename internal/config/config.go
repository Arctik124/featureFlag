package config

import (
	"errors"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL   string
	ServerAddress string
}

func Load() (Config, error) {
	_ = godotenv.Load()

	databaseURL, ok := os.LookupEnv("DATABASE_URL")
	if !ok || databaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}

	serverAddress, ok := os.LookupEnv("SERVER_ADDR")
	if !ok || serverAddress == "" {
		return Config{}, errors.New("SERVER_ADDR is required")
	}

	return Config{databaseURL, serverAddress}, nil
}
