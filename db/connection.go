package db

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var GDB *gorm.DB

func InitDB() error {

	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: Error loading .env file")
	}

	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")

	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		dbUser,
		dbPassword,
		dbHost,
		dbPort,
		dbName,
	)

	// ✅ GORM Logger Configuration
	newLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags),
		logger.Config{
			SlowThreshold: time.Second,
			LogLevel:      logger.Info, // IMPORTANT
			Colorful:      true,
		},
	)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: newLogger,
	})

	if err != nil {
		return fmt.Errorf("failed to open database connection: %w", err)
	}

	GDB = db

	log.Println("Successfully connected to MySQL database")

	// log.Println("Auto-migrating database models...")

	// err = GDB.AutoMigrate(
	// 	&models.BrokerMaster{},
	// 	&models.Role{},
	// 	&models.User{},
	// 	&models.RoleMenu{},
	// 	&models.Product{},
	// 	&models.Order{},
	// 	&models.OrderItem{},
	// )

	// if err != nil {
	// 	return fmt.Errorf("failed to auto-migrate tables: %w", err)
	// }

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
