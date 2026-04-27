package main

type Bahan struct {
	Nama    string
	Jumlah  int
	Expired string
}

var data = []Bahan{
	{"beras", 2, "2026-05-01"},
	{"telur", 10, "2026-04-30"},
	{"minyak", 5, "2026-05-10"},
}