package postgres

import (
	"apps/api/config"
	"apps/api/internal/models"
	"fmt"
	"log"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const (
	maxOpenConns    = 10
	connMaxLifetime = time.Minute * 2
	maxIdleConns    = 5
	connMacIdleTime = time.Second * 20
)

func NewDB(c *config.Config) (*gorm.DB, error) {
	connectionString := c.Database
	fmt.Println(connectionString)
	log.Println("Connecting to database...")

	db, err := gorm.Open(postgres.Open(connectionString), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})

	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	sqlDB.SetMaxOpenConns(maxOpenConns)
	sqlDB.SetConnMaxLifetime(connMaxLifetime)
	sqlDB.SetMaxIdleConns(maxIdleConns)
	sqlDB.SetConnMaxIdleTime(connMacIdleTime)

	if err = sqlDB.Ping(); err != nil {
		return nil, err
	}

	db.AutoMigrate(&models.Stock{})

	log.Println("Connected to database with GORM")
	return db, nil
}
