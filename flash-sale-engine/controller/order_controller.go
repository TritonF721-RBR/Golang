package controller

import (
	"flash-sale/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

// BuyProduct adalah handler untuk endpoint /buy
func BuyProduct(c *gin.Context) {
	buyerName := c.Query("buyer")
	if buyerName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Nama pembeli harus diisi"})
		return
	}

	// Lempar ke Antrean di Service
	select {
	case service.OrderQueue <- buyerName:
		c.JSON(http.StatusAccepted, gin.H{
			"status":  "Pesanan diterima, masuk antrean!",
			"buyer":   buyerName,
			"message": "Transaksi Anda sedang diproses oleh sistem.",
		})
	default:
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Server penuh, coba lagi."})
	}
}
