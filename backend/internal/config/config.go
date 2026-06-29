package config

import "os"

type Config struct {
	Port          string
	DatabaseURL   string
	DevUserID     string
	MigrationsDir string
	AutoMigrate   bool
}

func Load() Config {
	return Config{
		Port:          getEnv("PORT", "8080"),
		DatabaseURL:   os.Getenv("DATABASE_URL"),
		DevUserID:     getEnv("DEV_USER_ID", "00000000-0000-0000-0000-000000000001"),
		MigrationsDir: getEnv("MIGRATIONS_DIR", ""),
		AutoMigrate:   getEnv("AUTO_MIGRATE", "true") != "false",
	}
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
