package config

import "os"

type Config struct {
	Port     string
	DBURL    string
	JWTKey   string
}

func Load() *Config {
	return &Config{
		Port:   getEnv("PORT", "8080"),
		DBURL:  getEnv("DATABASE_URL", "postgres://powerloom_user:Gokul@localhost:5432/powerloom?sslmode=disable"),
		JWTKey: getEnv("JWT_KEY", "change-me"),
	}
}

func getEnv(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
