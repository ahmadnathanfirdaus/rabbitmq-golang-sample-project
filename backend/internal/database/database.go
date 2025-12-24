package database

import (
	"log"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"pdf-generator/internal/config"
	"pdf-generator/internal/models"
)

var DB *gorm.DB

func Connect(cfg *config.Config) (*gorm.DB, error) {
	var err error

	// Retry connection with exponential backoff
	for i := 0; i < 10; i++ {
		DB, err = gorm.Open(postgres.Open(cfg.GetDSN()), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Info),
		})
		if err == nil {
			break
		}
		log.Printf("Failed to connect to database (attempt %d/10): %v", i+1, err)
		time.Sleep(time.Duration(i+1) * time.Second)
	}

	if err != nil {
		return nil, err
	}

	// Configure connection pool
	sqlDB, err := DB.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	log.Println("Database connected successfully")
	return DB, nil
}

func Migrate() error {
	log.Println("Running database migrations...")
	err := DB.AutoMigrate(&models.Transaction{}, &models.ExportJob{})
	if err != nil {
		return err
	}
	log.Println("Migrations completed successfully")
	return nil
}
