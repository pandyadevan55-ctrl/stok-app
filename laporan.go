package main

import "fmt"

// Rekursif total stok
func totalStokRekursif(i int) int {
	if i == len(data) {
		return 0
	}
	return data[i].Jumlah + totalStokRekursif(i+1)
}

// Tampilkan laporan
func tampilLaporan() {
	fmt.Println("\n=== LAPORAN ===")
	fmt.Println("Total jenis bahan:", len(data))
	fmt.Println("Total stok:", totalStokRekursif(0))
}