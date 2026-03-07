package models

// Product merepresentasikan tabel di database
type Product struct {
	ID    uint   `gorm:"primaryKey"`
	Name  string `gorm:"size:255"`
	Stock int
}
