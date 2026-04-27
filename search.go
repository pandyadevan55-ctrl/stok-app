package main

import (
	"fmt"
	"sort"
)

// Binary Search (harus diurutkan dulu berdasarkan nama)
func binarySearch(target string) {
	// urutkan dulu
	sort.Slice(data, func(i, j int) bool {
		return data[i].Nama < data[j].Nama
	})

	kiri, kanan := 0, len(data)-1

	for kiri <= kanan {
		tengah := (kiri + kanan) / 2

		if data[tengah].Nama == target {
			fmt.Println("Ditemukan:", data[tengah])
			return
		} else if data[tengah].Nama < target {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}
	fmt.Println("Data tidak ditemukan")
}