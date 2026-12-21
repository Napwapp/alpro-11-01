package main
import "fmt"

type arrInt [100]int

// puluhan mengembalikan digit puluhan dari x, contoh: puluhan(1923) = 2
func puluhan(x int) int {
	return (x / 10) % 10
}

func idxPuluhanMax(A arrInt, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if puluhan(A[i]) > puluhan(A[idx]) ||
			(puluhan(A[i]) == puluhan(A[idx]) && A[i] > A[idx]) {
			idx = i
		}
	}
	return idx
}

func idxPuluhanMin(A arrInt, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if puluhan(A[i]) < puluhan(A[idx]) ||
			(puluhan(A[i]) == puluhan(A[idx]) && A[i] < A[idx]) {
			idx = i
		}
	}
	return idx
}

func main() {
	var A arrInt
	var n int
	
	fmt.Scan(&n)
	if n > len(A) {
		n = len(A)
	}
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
	fmt.Println("Digit puluhan terbesar:", A[idxPuluhanMax(A, n)])
	fmt.Println("Digit puluhan terkecil:", A[idxPuluhanMin(A, n)])
}
