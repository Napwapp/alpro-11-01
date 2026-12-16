package main

import "fmt"

const NMAX int = 24

type tabSuhu [NMAX]int

func bacaData(A *tabSuhu, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

func cariEkstrem(A tabSuhu, n int, suhuMax, suhuMin, jamMax, jamMin *int) {
	*suhuMax = 0
	*suhuMin = 0
	*jamMax = 0
	*jamMin = 0

	for i := 0; i < n; i++ {
		// suhuMax
		if A[i] > A[*suhuMax] {
			*suhuMax = i
			*jamMax = i
		} 

		// suhuMin
		if A[i] < A[*suhuMin] {
			*suhuMin = i
			*jamMin = i

		}
	}
}

func main() {
	var (
		A tabSuhu
		n, suhuMax, suhuMin, jamMax, jamMin int
	)

	fmt.Scan(&n)
	if n < 1 || n > NMAX {
		fmt.Println("N harus berada di rentang 1-24")
		return
	}

	bacaData(&A, n)
	cariEkstrem(A, n, &suhuMax, &suhuMin, &jamMax, &jamMin)

	selisih := A[suhuMax] - A[suhuMin]

	fmt.Printf("Suhu tertinggi: %d℃ pada jam %d\n", A[suhuMax], jamMax)
	fmt.Printf("Suhu terendah: %d℃ pada jam %d\n", A[suhuMin], jamMin)
	fmt.Printf("Selisih suhu: %d℃", selisih)
}
