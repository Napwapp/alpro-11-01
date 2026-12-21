package main

import "fmt"

func main() {
	var (
		nama string
		skorBahasaInggris, skorMatematika int
		rataRata int
	)

	// Membaca input dari pengguna
	fmt.Scan(&nama)
	fmt.Scan(&skorBahasaInggris)
	fmt.Scan(&skorMatematika)

	// Operasi
	totalSkor := skorBahasaInggris + skorMatematika
	rataRata = (totalSkor) / 2

	// Output
	fmt.Println(nama)
	fmt.Println(totalSkor)
	fmt.Println(rataRata)
}
