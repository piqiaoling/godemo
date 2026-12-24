package config

import "os"

type Config struct {
	Addr      string
	JWTSecret string
	DBDSN     string
	LogLevel  string
}

func Load() Config {
	cfg := Config{
		Addr:      ":8080",
		JWTSecret: "taskflow-dev-secret-at-least-32-bytes-long",
		DBDSN:     "file:taskflow?mode=memory&cache=shared",
		LogLevel:  "info",
	}
	if v := os.Getenv("ADDR"); v != "" {
		cfg.Addr = v
	}
	if v := os.Getenv("JWT_SECRET"); v != "" {
		cfg.JWTSecret = v
	}
	if v := os.Getenv("DB_DSN"); v != "" {
		cfg.DBDSN = v
	}
	if v := os.Getenv("LOG_LEVEL"); v != "" {
		cfg.LogLevel = v
	}
	return cfg
}
