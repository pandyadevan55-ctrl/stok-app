package main

import "fmt"

// Selection Sort berdasarkan tanggal expired
func selectionSortExpired() {
	for i := 0; i < len(data)-1; i++ {
		min := i
		for j := i + 1; j < len(data); j++ {
			if data[j].Expired < data[min].Expired {
				min = j
			}
		}
		data[i], data[min] = data[min], data[i]
	}
	fmt.Println("Data diurutkan berdasarkan tanggal expired")
}

// Insertion Sort berdasarkan jumlah stok
func insertionSortStok() {
	for i := 1; i < len(data); i++ {
		key := data[i]
		j := i - 1

		for j >= 0 && data[j].Jumlah > key.Jumlah {
			data[j+1] = data[j]
			j--
		}
		data[j+1] = key
	}
	fmt.Println("Data diurutkan berdasarkan jumlah stok")
}