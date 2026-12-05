package main
import "fmt"

const NMAX int = 100

type Penonton struct {
	ID, Nomorkursi int
	Nama           string
}

type arrPenonton [NMAX]Penonton

func idxGanjilMin(T arrPenonton, n int) int {
	idx := -1
	for i := 0; i < n; i++ {
		if T[i].Nomorkursi%2 != 0 && (idx == -1 || T[i].Nomorkursi < T[idx].Nomorkursi) {
			idx = i
		}
	}
	return idx
}

func idxGenapMax(T arrPenonton, n int) int {
	idx := -1
	for i := 0; i < n; i++ {
		if T[i].Nomorkursi%2 == 0 && (idx == -1 || T[i].Nomorkursi > T[idx].Nomorkursi) {
			idx = i
		}
	}
	return idx
}

func cetakPenonton(p Penonton) {
	fmt.Printf("ID: %d | Nama: %s | Kursi: %d\n", p.ID, p.Nama, p.Nomorkursi)
}

func main() {
	var (
		T arrPenonton
		n int
	)

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].ID, &T[i].Nama, &T[i].Nomorkursi)
	}

	ganjil := idxGanjilMin(T, n)
	genap := idxGenapMax(T, n)

	fmt.Println()
	
	fmt.Println("=== KURSI GANJIL (NOMOR TERKECIL) ===")
	if ganjil == -1 {
		fmt.Println("Tidak ada penonton kursi ganjil")
	} else {
		cetakPenonton(T[ganjil])
	}

	fmt.Println("=== KURSI GENAP (NOMOR TERBESAR) ===")
	if genap == -1 {
		fmt.Println("Tidak ada penonton kursi genap")
	} else {
		cetakPenonton(T[genap])
	}
}
