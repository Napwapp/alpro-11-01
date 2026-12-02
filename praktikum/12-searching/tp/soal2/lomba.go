package main

import "fmt"

const NMAX int = 100

type Peserta struct {
	id, nama string
	nilai    int
	durasi   int
}

type TabPeserta [NMAX]Peserta

// idxTerbaik: nilai tertinggi; jika sama, pilih durasi paling cepat.
func idxTerbaik(T TabPeserta, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if T[i].nilai > T[idx].nilai ||
			(T[i].nilai == T[idx].nilai && T[i].durasi < T[idx].durasi) {
			idx = i
		}
	}
	return idx
}

// idxTerendah: nilai terendah; jika sama, pilih durasi paling lama.
func idxTerendah(T TabPeserta, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if T[i].nilai < T[idx].nilai ||
			(T[i].nilai == T[idx].nilai && T[i].durasi > T[idx].durasi) {
			idx = i
		}
	}
	return idx
}

// diAtasRata: jumlah peserta dengan nilai di atas rata-rata seluruh peserta.
// Perbandingan nilai*n > total dipakai agar tidak ada pembulatan.
func diAtasRata(T TabPeserta, n int) int {
	total := 0
	for i := 0; i < n; i++ {
		total += T[i].nilai
	}
	count := 0
	for i := 0; i < n; i++ {
		if T[i].nilai*n > total {
			count++
		}
	}
	return count
}

func main() {
	var T TabPeserta
	var n int
	
	fmt.Scan(&n)
	for i := 0; i < n && i < NMAX; i++ {
		fmt.Scan(&T[i].id, &T[i].nama, &T[i].nilai, &T[i].durasi)
	}

	best := idxTerbaik(T, n)
	lowest := idxTerendah(T, n)

	fmt.Println("Peserta terbaik:", T[best].id, T[best].nama, T[best].nilai, T[best].durasi)
	fmt.Println("Peserta dengan nilai terendah:", T[lowest].id, T[lowest].nama, T[lowest].nilai, T[lowest].durasi)
	fmt.Println("Jumlah peserta di atas rata-rata:", diAtasRata(T, n))
}