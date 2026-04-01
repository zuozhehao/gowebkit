package database

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

// DB is a database client backed by GORM.
type DB struct {
	*gorm.DB
}

// Config holds connection pool and GORM settings.
type Config struct {
	MaxIdleConn     int
	MaxOpenConn     int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
	GormConfig      *gorm.Config
}

// Option configures Config.
type Option func(*Config)

func defaultConfig() *Config {
	return &Config{
		MaxIdleConn:     10,
		MaxOpenConn:     100,
		ConnMaxLifetime: time.Hour,
		ConnMaxIdleTime: 5 * time.Minute,
		GormConfig: &gorm.Config{
			NamingStrategy:         schema.NamingStrategy{SingularTable: true},
			SkipDefaultTransaction: true,
			PrepareStmt:            true,
		},
	}
}

// New opens a GORM database connection and returns a DB.
func New(ctx context.Context, dialector gorm.Dialector, opts ...Option) (*DB, error) {
	cfg := defaultConfig()
	for _, opt := range opts {
		opt(cfg)
	}

	if cfg.GormConfig == nil {
		return nil, fmt.Errorf("gorm config must not be nil")
	}

	db, err := gorm.Open(dialector, cfg.GormConfig)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("get sql.DB: %w", err)
	}

	sqlDB.SetMaxIdleConns(cfg.MaxIdleConn)
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConn)
	sqlDB.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	sqlDB.SetConnMaxIdleTime(cfg.ConnMaxIdleTime)

	if err := sqlDB.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("ping database: %w", err)
	}

	return &DB{DB: db}, nil
}

// Close closes the underlying database connection pool.
func (db *DB) Close() error {
	if db == nil || db.DB == nil {
		return nil
	}

	sqlDB, err := db.DB.DB()
	if err != nil {
		return fmt.Errorf("get sql.DB: %w", err)
	}

	if err := sqlDB.Close(); err != nil {
		return fmt.Errorf("close database: %w", err)
	}

	return nil
}

// WithConfig applies fn to Config.
func WithConfig(fn func(*Config)) Option {
	return func(cfg *Config) {
		fn(cfg)
	}
}
