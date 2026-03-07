package main

import (
	"fmt"
	"net/http"
	"sync"
	"time"
)

func main() {
	totalRequests := 10000 // Menembakkan 10.000 pembeli fiktif
	var wg sync.WaitGroup

	fmt.Printf("🚀 Memulai serangan Flash Sale dengan %d request...\n", totalRequests)
	startTime := time.Now()

	// Menjalankan 10.000 Goroutines sekaligus!
	for i := 1; i <= totalRequests; i++ {
		wg.Add(1)
		go func(buyerID int) {
			defer wg.Done()
			url := fmt.Sprintf("http://localhost:8080/buy?buyer=Pasukan-%d", buyerID)
			// Menembak endpoint POST kita
			http.Post(url, "application/json", nil)
		}(i)
	}

	// Menunggu semua tembakan selesai
	wg.Wait()
	fmt.Printf("⏱️ Serangan selesai dalam waktu: %v\n", time.Since(startTime))
	fmt.Println("Silakan cek Terminal Server Utama dan sisa stok di pgAdmin!")
}
