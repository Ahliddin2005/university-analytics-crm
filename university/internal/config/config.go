package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL    string
	JWTSecret      string
	ServerPort     string
	DefaultRiskThr float64
}

func Load() Config {
	_ = godotenv.Load()

	cfg := Config{
		DatabaseURL:    getenv("DATABASE_URL", ""),
		JWTSecret:      getenv("JWT_SECRET", "dev-secret-change"),
		ServerPort:     getenv("PORT", "8080"),
		DefaultRiskThr: getenvFloat("DROPOUT_RISK_THRESHOLD", 0.55),
	}

	if cfg.DatabaseURL == "" {
		log.Println("DATABASE_URL is empty")
	}

	return cfg
}

func getenv(key, def string) string {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	return v
}

func getenvFloat(key string, def float64) float64 {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return def
	}
	return f
}
