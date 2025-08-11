package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Env      string
	HTTPPort int
	DBURL    string
}

func Load() *Config {
	_ = godotenv.Load() // đọc .env nếu có
	port, _ := strconv.Atoi(getEnv("PORT", "8080"))
	return &Config{
		Env:      getEnv("APP_ENV", "development"),
		HTTPPort: port,
		DBURL:    getEnv("DATABASE_URL", ""),
	}
}

func getEnv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}