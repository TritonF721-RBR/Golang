package repository

import (
	"flash-sale/config"
	"flash-sale/models"

	"gorm.io/gorm"
)

// DecreaseStock menjalankan query Atomic Update
func DecreaseStock(productID uint) bool {
	result := config.DB.Model(&models.Product{}).
		Where("id = ? AND stock > ?", productID, 0).
		UpdateColumn("stock", gorm.Expr("stock - ?", 1))

	// Jika RowsAffected > 0, berarti stok berhasil dipotong
	return result.RowsAffected > 0
}
