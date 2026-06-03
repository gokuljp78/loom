package config

import (
	"fmt"
	"os"
)

type Config struct {
	Port     string
	DSN      string
	JWTKey   string
}

func Load() *Config {
	host := getEnv("DB_HOST", "127.0.0.1")
	port := getEnv("DB_PORT", "3306")
	user := getEnv("DB_USER", "root")
	pass := getEnv("DB_PASSWORD", "")
	name := getEnv("DB_NAME", "powerloom")

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&charset=utf8mb4&multiStatements=true",
		user, pass, host, port, name,
	)

	return &Config{
		Port:   getEnv("PORT", "8080"),
		DSN:    dsn,
		JWTKey: getEnv("JWT_KEY", "change-me"),
	}
}

func getEnv(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
