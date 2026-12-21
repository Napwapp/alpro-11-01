package main
import "fmt"

const NMAX = 1000
type tabInt [NMAX]int

func insertionSort(T *tabInt, n int) {
	var i, j, temp int
	for i = 1; i < n; i++ {
		temp = T[i]
		j = i - 1
		for j >= 0 && T[j] > temp {
			T[j+1] = T[j]
			j--
		}
		T[j+1] = temp
	}
}

func cariPasanganTerdekat(T tabInt, n int, a, b, jarak *int) {
	var selisih int
	*a = T[0]
	*b = T[1]
	*jarak = T[1] - T[0]
	
	for i := 2; i < n; i++ {
		selisih = T[i] - T[i-1]
		if selisih < *jarak {
			*jarak = selisih
			*a = T[i-1]
			*b = T[i]
		}
	}
}

func main() {
	var T tabInt
	var n, a, b, jarak int

	fmt.Scan(&n)
	if n > NMAX {
		n = NMAX
	}
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i])
	}

	if n >= 2 {
		insertionSort(&T, n)
		cariPasanganTerdekat(T, n, &a, &b, &jarak)
		fmt.Println(a, b, jarak)
	}
}
