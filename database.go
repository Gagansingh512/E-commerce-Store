package database

import (
	"fmt"
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"ecommerce-backend/models"
)

var DB *gorm.DB

func InitDB() {
	var err error

	host := getEnv("DB_HOST", "localhost")
	port := getEnv("DB_PORT", "5432")
	user := getEnv("DB_USER", "postgres")
	password := getEnv("DB_PASSWORD", "password")
	dbname := getEnv("DB_NAME", "ecommerce")

	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)

	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	log.Println("Database connected successfully")

	// Auto migrate the schema
	err = DB.AutoMigrate(
		&models.User{},
		&models.Item{},
		&models.Cart{},
		&models.CartItem{},
		&models.Order{},
		&models.OrderItem{},
	)
	if err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	log.Println("Database migration completed")

	// Seed some initial data
	seedData()
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func seedData() {
	// Seed some items if none exist
	var count int64
	DB.Model(&models.Item{}).Count(&count)
	
	if count == 0 {
		items := []models.Item{
			{Name: "Laptop", Price: 999.99, Description: "High-performance laptop"},
			{Name: "Smartphone", Price: 699.99, Description: "Latest smartphone"},
			{Name: "Headphones", Price: 199.99, Description: "Wireless headphones"},
			{Name: "Tablet", Price: 399.99, Description: "10-inch tablet"},
			{Name: "Smart Watch", Price: 299.99, Description: "Fitness tracking watch"},
		}

		for _, item := range items {
			DB.Create(&item)
		}
		log.Println("Seeded initial items")
	}
}