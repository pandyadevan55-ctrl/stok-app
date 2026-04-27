package main

import "fmt"

func tampil() {
	for _, d := range data {
		fmt.Println(d.Nama, d.Jumlah, d.Expired)
	}
}

func main() {
	selectionSortExpired()
	tampil()
	tampilLaporan()
}