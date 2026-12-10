package main
import "fmt"

type Peserta struct {
	id, nama      string
	nilai, durasi int
}

type TabPeserta [100]Peserta

func selectionSortPeserta(T *TabPeserta, n int) {
	var (
		temp Peserta
		i, j, idx int
	)

	for i = 0; i < n-1; i++ {
		idx = i
		for j = i + 1; j < n; j++ {
			if T[j].nilai > T[idx].nilai || (T[j].nilai == T[idx].nilai && T[j].durasi < T[idx].durasi) {
				idx = j
			}
		}
		
		temp = T[i] 
		T[i] = T[idx]
		T[idx] = temp 
	}
}

func cariID(T TabPeserta, n int, id string) int {
	var i int

	for i = 0; i < n; i++ {
		if T[i].id == id {
			return i
		}
	}
	return -1
}

func main() {
	var (
		T TabPeserta
		n, i, idx int
		id string
	)

	fmt.Scan(&n)
	if n < 1 || n > len(T) {
		return
	}

	for i = 0; i < n; i++ {
		fmt.Scan(&T[i].id, &T[i].nama, &T[i].nilai, &T[i].durasi)
	}
	fmt.Scan(&id)

	selectionSortPeserta(&T, n)

	fmt.Println("Data setelah diurutkan:")
	for i = 0; i < n; i++ {
		fmt.Println(T[i].id, T[i].nama, T[i].nilai, T[i].durasi)
	}

	idx = cariID(T, n, id)
	if idx == -1 {
		fmt.Printf("Peserta dengan ID %s tidak ditemukan\n", id)
	} else {
		fmt.Printf("Peserta %s (%s) berada di peringkat ke-%d\n", T[idx].id, T[idx].nama, idx+1)
	}
}