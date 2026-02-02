// ============================================================
// @file: config.go
// @author: Yosemar Andrade
// @date: 2026-01-29
// @lastModified: 2026-01-29
// @description: Gestión de la configuración y variables de entorno.
// ============================================================
package config

import (
	"log"
	"os"
	"path/filepath"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Env                         string
	Port                        int
	APIVersion                  string
	JWTSecret                   string
	JWTExpirationMinutes        int
	JWTRefreshExpirationMinutes int
	DatabaseURL                 string
	BCryptCost                  int

	DBMaxConns               int32
	DBMinConns               int32
	DBMaxConnLifetimeMinutes int
	DBMaxConnIdleTimeMinutes int

	DBName string
	DBHost string
	DBPort string

	RedisHost       string
	RedisPort       int
	RedisPassword   string
	RedisDB         int
	RedisExpiration int
}

func Load() *Config {

	if root := findProjectRoot(); root != "" {
		_ = godotenv.Load(filepath.Join(root, ".env"))
	}

	cfg := &Config{
		Env:                      getEnv("APP_ENV", "local"),
		Port:                     getEnvAsInt("APP_PORT", 8081),
		APIVersion:               getEnv("API_VERSION", "v1"),
		DatabaseURL:              mustGetEnv("DATABASE_URL"),
		DBMaxConns:               int32(getEnvAsInt("DB_MAX_CONNS", 10)),
		DBMinConns:               int32(getEnvAsInt("DB_MIN_CONNS", 2)),
		DBMaxConnLifetimeMinutes: getEnvAsInt("DB_MAX_CONN_LIFETIME_MINUTES", 30),
		DBMaxConnIdleTimeMinutes: getEnvAsInt("DB_MAX_CONN_IDLE_TIME_MINUTES", 15),
		DBName:                   getEnv("DB_NAME", "unknown_db"),
		DBHost:                   getEnv("DB_HOST", "localhost"),
		DBPort:                   getEnv("DB_PORT", "5432"),
	}

	cfg.BCryptCost = getEnvAsInt("BCRYPT_COST", 10)
	cfg.JWTSecret = mustGetEnv("JWT_SECRET")
	cfg.JWTExpirationMinutes = getEnvAsInt("JWT_EXPIRATION_MINUTES", 60)
	cfg.JWTRefreshExpirationMinutes = getEnvAsInt("JWT_REFRESH_EXPIRATION_MINUTES", 10080)

	cfg.RedisHost = getEnv("REDIS_HOST", "localhost")
	cfg.RedisPort = getEnvAsInt("REDIS_PORT", 6379)
	cfg.RedisPassword = getEnv("REDIS_PASSWORD", "")
	cfg.RedisDB = getEnvAsInt("REDIS_DB", 0)
	cfg.RedisExpiration = getEnvAsInt("REDIS_EXPIRATION_MINUTES", 60)

	return cfg
}

func getEnv(key, defaultValue string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return defaultValue
}

func mustGetEnv(key string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	log.Fatalf("missing required env: %s", key)
	return ""
}

func getEnvAsInt(key string, defaultValue int) int {
	if v, ok := os.LookupEnv(key); ok {
		i, err := strconv.Atoi(v)
		if err != nil {
			log.Fatalf("invalid int env %s=%s", key, v)
		}
		return i
	}
	return defaultValue
}
