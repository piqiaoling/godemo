package main

import (
	"errors"
	"os"
)

type Config struct {
	Addr      string
	JWTSecret string
	LogLevel  string
}

func LoadConfig() (Config, error) {
	cfg := Config{
		Addr:      os.Getenv("ADDR"),
		JWTSecret: os.Getenv("JWT_SECRET"),
		LogLevel:  os.Getenv("LOG_LEVEL"),
	}
	if cfg.Addr == "" {
		cfg.Addr = ":8080"
	}
	if cfg.LogLevel == "" {
		cfg.LogLevel = "info"
	}
	if cfg.JWTSecret == "" {
		return Config{}, errors.New("缺少必需配置 JWT_SECRET")
	}
	return cfg, nil
}
