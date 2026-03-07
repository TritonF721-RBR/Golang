package service

import (
	"flash-sale/repository"
	"fmt"
)

// OrderQueue adalah Channel penampung pesanan
var OrderQueue = make(chan string, 50000)

// StartWorkers menjalankan Goroutines di latar belakang
func StartWorkers() {
	for i := 1; i <= 5; i++ {
		go processQueue()
	}
}

func processQueue() {
	for buyer := range OrderQueue {
		// Panggil Repository untuk memotong stok Poco F3 (ID: 1)
		success := repository.DecreaseStock(1)

		if success {
			fmt.Printf("✅ Sukses! %s berhasil membeli.\n", buyer)
		} else {
			fmt.Printf("❌ Gagal! %s kehabisan barang.\n", buyer)
		}
	}
}
