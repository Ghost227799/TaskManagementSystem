package database

import (
	"fmt"
	"time"

	"task-management-service/internal/config"
	"task-management-service/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// PostgreSQL represents a PostgreSQL database connection
type PostgreSQL struct {
	DB *gorm.DB
}

// NewPostgreSQL creates a new PostgreSQL connection
func NewPostgreSQL(cfg config.DatabaseConfig) (*PostgreSQL, error) {
	gormConfig := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	}

	db, err := gorm.Open(postgres.Open(cfg.DSN()), gormConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	// Configure connection pool
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(cfg.ConnMaxLifetime)

	return &PostgreSQL{DB: db}, nil
}

// Migrate runs database migrations
func (p *PostgreSQL) Migrate() error {
	return p.DB.AutoMigrate(
		&models.User{},
		&models.Task{},
	)
}

// Close closes the database connection
func (p *PostgreSQL) Close() error {
	sqlDB, err := p.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

// Ping checks if the database connection is alive
func (p *PostgreSQL) Ping() error {
	sqlDB, err := p.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Ping()
}

// Health returns database health information
func (p *PostgreSQL) Health() map[string]interface{} {
	sqlDB, err := p.DB.DB()
	if err != nil {
		return map[string]interface{}{
			"status": "unhealthy",
			"error":  err.Error(),
		}
	}

	stats := sqlDB.Stats()
	return map[string]interface{}{
		"status":           "healthy",
		"open_connections": stats.OpenConnections,
		"idle_connections": stats.Idle,
		"in_use":           stats.InUse,
		"wait_count":       stats.WaitCount,
		"wait_duration":    stats.WaitDuration.String(),
		"max_open_conns":   stats.MaxOpenConnections,
	}
}

// WithTransaction executes a function within a transaction
func (p *PostgreSQL) WithTransaction(fn func(tx *gorm.DB) error) error {
	return p.DB.Transaction(fn)
}

// ConnMaxLifetime returns the connection max lifetime
func (p *PostgreSQL) ConnMaxLifetime() time.Duration {
	sqlDB, err := p.DB.DB()
	if err != nil {
		return 0
	}
	stats := sqlDB.Stats()
	_ = stats
	return time.Duration(5 * time.Minute)
}
