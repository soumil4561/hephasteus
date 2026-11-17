package database

import (
	"fmt"
	"log"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type PostgresConfig struct {
	Host                 string
	Port                 string
	Username             string
	Password             string
	Database             string
	SSLMode              string
	MaxOpenConns         uint
	MaxIdleConns         uint
	ConnMaxLifetimeInSec uint
	ConnMaxIdleTimeInSec uint
}

func NewPostgres(cfg PostgresConfig) (*gorm.DB, error) {
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s", cfg.Host, cfg.Port, cfg.Username, cfg.Password, cfg.Database, cfg.SSLMode)
	db, err := gorm.Open(postgres.New(postgres.Config{DSN: dsn}), &gorm.Config{})
	if err != nil {
		log.Printf("Failed to acquire database connection %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get database instance: %w", err)
	}
	sqlDB.SetMaxOpenConns(int(cfg.MaxOpenConns))
	sqlDB.SetMaxIdleConns(int(cfg.MaxIdleConns))
	sqlDB.SetConnMaxLifetime(time.Duration(cfg.ConnMaxLifetimeInSec) * time.Second)
	sqlDB.SetConnMaxIdleTime(time.Duration(cfg.ConnMaxIdleTimeInSec) * time.Second)

	return db, nil
}
