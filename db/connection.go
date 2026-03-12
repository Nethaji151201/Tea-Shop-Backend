package db

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"tea-shop-backend/models"
)

var GDB *gorm.DB

// InitDB initializes the database connection
func InitDB() error {
	// Load environment variables from .env file
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: Error loading .env file, continuing with existing OS environment variables")
	}

	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local", dbUser, dbPassword, dbHost, dbPort, dbName)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("failed to open database connection: %w", err)
	}

	GDB = db
	log.Println("Successfully connected to MySQL database using GORM")

	// Auto-migrate tables
	log.Println("Auto-migrating database models...")
	err = GDB.AutoMigrate(
		&models.BrokerMaster{},
		&models.Role{},
		&models.User{},
		&models.RoleMenu{},
		&models.Product{},
		&models.Order{},
		&models.OrderItem{},
	)
	if err != nil {
		return fmt.Errorf("failed to auto-migrate tables: %w", err)
	}

	return nil
}

// CloseDB closes the database connection
func CloseDB() {
	if GDB != nil {
		sqlDB, err := GDB.DB()
		if err == nil {
			sqlDB.Close()
		}
	}
}
