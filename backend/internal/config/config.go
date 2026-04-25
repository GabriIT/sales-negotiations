package config

import "os"

type Config struct {
	DatabaseURL       string
	APIAddr           string
	CORSAllowedOrigin string
	OllamaBaseURL     string
	OllamaModel       string
}

func Load() Config {
	return Config{
		DatabaseURL:       env("DATABASE_URL", "postgres://negotiation:negotiation@localhost:55432/price_negotiation?sslmode=disable"),
		APIAddr:           env("API_ADDR", ":8080"),
		CORSAllowedOrigin: env("CORS_ALLOWED_ORIGIN", "http://localhost:5173,http://localhost:5174"),
		OllamaBaseURL:     env("OLLAMA_BASE_URL", "http://localhost:11434"),
		OllamaModel:       env("OLLAMA_MODEL", "qwen3.5:9b"),
	}
}

func env(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
