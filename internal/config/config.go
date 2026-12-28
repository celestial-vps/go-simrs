// Package config memuat environment, koneksi PostgreSQL (GORM), dan Redis.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config berisi seluruh pengaturan aplikasi.
type Config struct {
	AppEnv      string
	AppPort     string
	CORSOrigins []string

	DBHost         string
	DBPort         string
	DBUser         string
	DBPassword     string
	DBName         string
	DBSSLMode      string
	DBTimezone     string
	DBMaxOpenConns int
	DBMaxIdleConns int

	RedisAddr     string
	RedisPassword string
	RedisDB       int

	JWTAccessSecret  string
	JWTRefreshSecret string
	JWTAccessTTL     time.Duration
	JWTRefreshTTL    time.Duration

	UploadDir string

	// PacsViewerURL template viewer PACS (mis. OHIF): {uid} = StudyInstanceUID, {accession} = nomor aksesi. Kosong = tanpa viewer.
	PacsViewerURL string
}

// Load membaca .env (bila ada) lalu environment proses.
func Load() (*Config, error) {
	// .env bersifat opsional: environment proses selalu menang.
	_ = godotenv.Load(".env")

	cfg := &Config{
		AppEnv:      getEnv("APP_ENV", "local"),
		AppPort:     getEnv("APP_PORT", "8080"),
		CORSOrigins: splitCSV(getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:4200")),

		DBHost:         getEnv("DB_HOST", "localhost"),
		DBPort:         getEnv("DB_PORT", "5432"),
		DBUser:         getEnv("DB_USER", "postgres"),
		DBPassword:     getEnv("DB_PASSWORD", ""),
		DBName:         getEnv("DB_NAME", "simrs"),
		DBSSLMode:      getEnv("DB_SSLMODE", "disable"),
		DBTimezone:     getEnv("DB_TIMEZONE", "Asia/Jakarta"),
		DBMaxOpenConns: getInt("DB_MAX_OPEN_CONNS", 50),
		DBMaxIdleConns: getInt("DB_MAX_IDLE_CONNS", 10),

		RedisAddr:     getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPassword: getEnv("REDIS_PASSWORD", ""),
		RedisDB:       getInt("REDIS_DB", 0),

		JWTAccessSecret:  getEnv("JWT_ACCESS_SECRET", ""),
		JWTRefreshSecret: getEnv("JWT_REFRESH_SECRET", ""),
		JWTAccessTTL:     time.Duration(getInt("JWT_ACCESS_TTL_MINUTES", 15)) * time.Minute,
		JWTRefreshTTL:    time.Duration(getInt("JWT_REFRESH_TTL_HOURS", 168)) * time.Hour,

		UploadDir: getEnv("UPLOAD_DIR", "./storage"),

		PacsViewerURL: getEnv("PACS_VIEWER_URL", ""),
	}

	if len(cfg.JWTAccessSecret) < 32 || len(cfg.JWTRefreshSecret) < 32 {
		return nil, fmt.Errorf("JWT_ACCESS_SECRET dan JWT_REFRESH_SECRET wajib diisi minimal 32 karakter")
	}
	return cfg, nil
}

// IsProduction memberi tahu apakah mode produksi.
func (c *Config) IsProduction() bool { return strings.EqualFold(c.AppEnv, "production") }

func getEnv(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return def
}

func getInt(key string, def int) int {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}

func splitCSV(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
