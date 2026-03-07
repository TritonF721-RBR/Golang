package main

import (
	"flash-sale/config"
	"flash-sale/controller"
	"flash-sale/service"
	"fmt"

	"github.com/gin-gonic/gin"
)

func main() {
	// 1. Inisiasi Database
	config.ConnectDatabase()

	// 2. Jalankan Pasukan Pekerja Latar Belakang (Goroutines)
	service.StartWorkers()

	// 3. Siapkan Router Gin
	r := gin.Default()

	// 4. Daftarkan Endpoint
	r.POST("/buy", controller.BuyProduct)

	// 5. Nyalakan Server
	fmt.Println("⚡ Server Flash Sale berjalan di port 8080...")
	r.Run(":8080")
}
