package config

import (
	"fmt"
	"net"
	"net/url"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// NewDatabase membuka pool koneksi PostgreSQL via GORM.
// Skema dikelola migrasi SQL murni (folder migrations); db.AutoMigrate() sengaja tidak dipakai.
func NewDatabase(cfg *Config) (*gorm.DB, error) {
	// DSN berformat URL (di-encode net/url): password kosong atau berisi spasi/kutip/@ tetap aman,
	// dan parameter runtime (TimeZone) dikirim apa adanya.
	dsn := (&url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(cfg.DBUser, cfg.DBPassword),
		Host:     net.JoinHostPort(cfg.DBHost, cfg.DBPort),
		Path:     "/" + cfg.DBName,
		RawQuery: url.Values{"sslmode": {cfg.DBSSLMode}, "TimeZone": {cfg.DBTimezone}}.Encode(),
	}).String()

	logLevel := logger.Warn
	if !cfg.IsProduction() && cfg.AppEnv == "debug" {
		logLevel = logger.Info
	}

	db, err := gorm.Open(postgres.New(postgres.Config{DSN: dsn, PreferSimpleProtocol: false}), &gorm.Config{
		Logger:                 logger.Default.LogMode(logLevel),
		SkipDefaultTransaction: true, // transaksi dibuat eksplisit lewat db.Transaction()
		PrepareStmt:            true,
		NowFunc:                func() time.Time { return time.Now() },
	})
	if err != nil {
		return nil, fmt.Errorf("gagal membuka koneksi PostgreSQL: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(cfg.DBMaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.DBMaxIdleConns)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)
	sqlDB.SetConnMaxIdleTime(10 * time.Minute)

	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("PostgreSQL tidak dapat dijangkau di %s:%s: %w", cfg.DBHost, cfg.DBPort, err)
	}
	return db, nil
}
