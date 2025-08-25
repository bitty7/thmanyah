package database

import (
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"thmanyah/shared/config"
	"thmanyah/shared/domain"
)

type Connection struct {
	DB *gorm.DB
}

func NewConnection(cfg *config.Config) (*Connection, error) {
	dsn := cfg.GetDatabaseDSN()

	gormLogger := logger.Default
	if cfg.Server.Environment == "development" {
		gormLogger = logger.Default.LogMode(logger.Info)
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: gormLogger,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get underlying SQL DB: %w", err)
	}

	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)

	conn := &Connection{DB: db}
	
	if err := conn.AutoMigrate(); err != nil {
		return nil, fmt.Errorf("failed to auto-migrate schema: %w", err)
	}

	return conn, nil
}

func (c *Connection) AutoMigrate() error {
	if err := c.DB.Exec("CREATE EXTENSION IF NOT EXISTS \"uuid-ossp\"").Error; err != nil {
		return fmt.Errorf("failed to create UUID extension: %w", err)
	}

	models := []interface{}{
		&domain.ContentReference{},
		&domain.CustomMetadata{},
		&domain.BusinessLogic{},
		&domain.UserInteraction{},
	}

	for _, model := range models {
		if err := c.DB.AutoMigrate(model); err != nil {
			return fmt.Errorf("failed to migrate model %T: %w", model, err)
		}
	}

	return nil
}

func (c *Connection) Close() error {
	sqlDB, err := c.DB.DB()
	if err != nil {
		return fmt.Errorf("failed to get underlying SQL DB: %w", err)
	}
	return sqlDB.Close()
}

func (c *Connection) GetDB() *gorm.DB {
	return c.DB
}
