package main

import (
	"fmt"
	"strings"
)

const NMAX int = 100
type kamar struct {
	nomor, harga int
	tipe, status string
}

type tabKamar [NMAX]kamar

func inputData(T *tabKamar, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].nomor, &T[i].tipe)

		for {
			switch strings.ToLower(T[i].tipe) {
			case "standard":
				T[i].tipe = "Standard"
			case "deluxe":
				T[i].tipe = "Deluxe"
			case "suite":
				T[i].tipe = "Suite"
			default:
				fmt.Println("Masukkan tipe Standard atau Deluxe atau Suite")
				fmt.Scan(&T[i].tipe)
				continue
			}
			break
		}

		fmt.Scan(&T[i].harga, &T[i].status)
		for {
			switch strings.ToLower(T[i].status) {
			case "kosong":
				T[i].status = "Kosong"
			case "terisi":
				T[i].status = "Terisi"
			default:
				fmt.Println("Masukkan status Terisi atau Kosong")
				fmt.Scan(&T[i].status)
				continue
			}
			break
		}
	}
}

func insertionSortHarga(T *tabKamar, n int) {
	var pass, i int

	for pass = 1; pass < n; pass++ {
		temp := T[pass]
		i = pass

		for i > 0 && T[i-1].harga > temp.harga {
			T[i] = T[i-1]
			i--
		}

		T[i] = temp
	}
}

func cetakDaftar(T tabKamar, n int) {
	for i := 0; i < n; i++ {
		fmt.Printf("%d %s Rp%d %s\n", T[i].nomor, T[i].tipe, T[i].harga, T[i].status,)
	}
}

func cariKosong(T tabKamar, n int, tipe string) int {
	for i := 0; i < n; i++ {
		if T[i].tipe == tipe && T[i].status == "Kosong" {
			return i
		}
	}

	return -1
}

func prosesQuery(T tabKamar, n, q int) {
	var pencarian []string

	for i := 0; i < q; i++ {
		var tipe string
		fmt.Scan(&tipe)

		for {
			switch strings.ToLower(tipe) {
			case "standard":
				tipe = "Standard"
			case "deluxe":
				tipe = "Deluxe"
			case "suite":
				tipe = "Suite"
			default:
				fmt.Print("Masukkan tipe Standard atau Deluxe atau Suite: ")
				fmt.Scan(&tipe)
				continue
			}
			break
		}

		pencarian = append(pencarian, tipe)
	}

	fmt.Println()
	fmt.Println("Hasil pencarian")
	for _, tipe := range pencarian {
		idx := cariKosong(T, n, tipe)

		if idx == -1 {
			fmt.Printf("%s: Tidak ada kamar kosong\n", tipe)
		} else {
			fmt.Printf("%s: kamar %d dengan harga Rp%d\n", tipe, T[idx].nomor, T[idx].harga)
		}
	}
}

func main() {
	var (
		T tabKamar
		n, q int
	)
	// N jumlah kamar
	// Q kamar yang dicari

	fmt.Scan(&n, &q)
	inputData(&T, n)
	insertionSortHarga(&T, n)

	// kamar harga termura
	fmt.Println()
	fmt.Println("Daftar Kamar (Harga Termurah)")
	cetakDaftar(T, n)

	// Pencarian
	fmt.Println()
	prosesQuery(T, n, q)
}