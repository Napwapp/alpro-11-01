package main

import "fmt"

const NMAX = 100

type Penonton struct {
	ID         int
	NomorKursi int
	Nama       string
}

type arrPenonton [NMAX]Penonton

func selectionSortKursi(T *arrPenonton, n int) {
	for i := 0; i < n-1; i++ {
		idxMin := i
		for j := i + 1; j < n; j++ {
			if T[j].NomorKursi < T[idxMin].NomorKursi {
				idxMin = j
			}
		}
		T[i], T[idxMin] = T[idxMin], T[i] // swap
	}
}

func cariKursi(T arrPenonton, n, k int) (int) {
	left, right := 0, n-1
	for left <= right {
		mid := left + (right-left)/2
		if k < T[mid].NomorKursi {
			right = mid - 1
		} else if k > T[mid].NomorKursi {
			left = mid + 1
		} else {
			return mid
		}
	}
	return -1
}

func main() {
	var T arrPenonton
	var n, q int

	// 1. Semua masukan dibaca di awal
	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].ID, &T[i].Nama, &T[i].NomorKursi)
	}

	fmt.Scan(&q)
	k := make([]int, q)
	for i := 0; i < q; i++ {
		fmt.Scan(&k[i])
	}

	// 2. Baru diproses dan ditampilkan
	selectionSortKursi(&T, n)

	fmt.Println("=== DAFTAR PENONTON (URUT NOMOR KURSI) ===")
	for i := 0; i < n; i++ {
		fmt.Printf("Kursi %d: %s (ID %d)\n", T[i].NomorKursi, T[i].Nama, T[i].ID)
	}
	
	fmt.Println()
	fmt.Println("=== HASIL PENCARIAN ===")
	for _, k := range k {
		idx := cariKursi(T, n, k)
		if idx == -1 {
			fmt.Printf("Kursi %d kosong\n", k)
		} else {
			fmt.Printf("Kursi %d ditempati %s\n", k, T[idx].Nama)
		}
	}
}