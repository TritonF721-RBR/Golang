package config

import (
	"flash-sale/models" // Sesuaikan dengan nama modul di go.mod kamu
	"fmt"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {
	dsn := "host=localhost user=postgres password=admin123 dbname=flashsale_db port=5432 sslmode=disable TimeZone=Asia/Jakarta"
	var err error

	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("❌ Gagal menyambung ke database:", err)
	}

	fmt.Println("✅ Database Terhubung dengan Sukses!")

	DB.AutoMigrate(&models.Product{})

	// Seeding data awal
	var count int64
	DB.Model(&models.Product{}).Count(&count)
	if count == 0 {
		DB.Create(&models.Product{Name: "Poco F3", Stock: 100})
	}
}
