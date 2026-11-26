package main

import "fmt"

const NMAX int = 100

type book struct {
	code, title string
	borrowed    int
	pages       int
}
type books [NMAX]book

func bacaData(T *books, n *int) {
	var code string
	*n = 0

	fmt.Scan(&code)
	for code != "SELESAI" && *n < NMAX {
		T[*n].code = code
		fmt.Scan(&T[*n].title, &T[*n].borrowed, &T[*n].pages)
		*n++

		fmt.Scan(&code)
	}
}

func cetakData(T books, n int) {
	for i := 0; i < n; i++ {
		fmt.Println(T[i].code, T[i].title, T[i].borrowed, T[i].pages)
	}
}

func hapusBuku(T *books, n *int, x int) {
	for i := 0; i < *n; {
		if T[i].borrowed < x {
			for j := i; j < *n-1; j++ {
				T[j] = T[j+1]
			}
			*n = *n - 1
		} else {
			i++
		}
	}
}

func totalPinjam(T books, n int) int {
	var total int
	for i := 0; i < n; i++ {
		total += T[i].borrowed
	}
	return total
}

func idxFavorit(T books, n int) int {
	if n == 0 {
		return -1
	}

	terFavorit := 0
	for i := 1; i < n; i++ {
		if (T[i].borrowed > T[terFavorit].borrowed) ||
			(T[i].borrowed == T[terFavorit].borrowed && T[i].pages < T[terFavorit].pages) {
			terFavorit = i
		}
	}
	return terFavorit
}

func main() {
	var T books
	var n, x int

	// Input
	bacaData(&T, &n)
	fmt.Scan(&x)

	// Data awal
	fmt.Println()
	fmt.Println("Data awal:")
	cetakData(T, n)

	// Hapus & data setetlah dihapus
	fmt.Println()
	hapusBuku(&T, &n, x)
	fmt.Printf("Data setelah penghapusan (peminjaman >= %d):\n", x)
	if n == 0 {
		fmt.Println("Tidak ada buku tersisa")
		return
	}
	cetakData(T, n)

	fmt.Println()
	fmt.Println("Total peminjaman:", totalPinjam(T, n))
	idx := idxFavorit(T, n)
	fmt.Println("Buku paling sering dipinjam:")
	fmt.Println(T[idx].code, T[idx].title, T[idx].borrowed, T[idx].pages)
}