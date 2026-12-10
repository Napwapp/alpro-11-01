package main
import "fmt"

type arrInt [100]int

func puluhan(x int) int {
	return (x / 10) % 10
}

func lebihKecil(a, b int) bool {
	pa, pb := puluhan(a), puluhan(b)
	if pa != pb {
		return pa < pb
	}
	return a < b
}

func insertionSortPuluhan(A *arrInt, n int) {
	var i, j, temp int

	for i = 1; i < n; i++ {
		temp = A[i] // indeks ke 2

		j = i - 1 // indeks ke 1
		for j >= 0 && lebihKecil(temp, A[j]) {
			A[j+1] = A[j]
			j--
		}
		A[j+1] = temp
	}
}

func cariPuluhan(A arrInt, n, d int) {
	var (
		i int
		ketemu bool
	)

	ketemu = false
	for i = 0; i < n; i++ {
		if puluhan(A[i]) == d {
			if ketemu {
				fmt.Print(" ")
			}
			fmt.Print(A[i])
			ketemu = true
		}
	}
	if !ketemu {
		fmt.Print("tidak ada")
	}
	fmt.Println()
}

func main() {
	var A arrInt
	var n, d, i int

	fmt.Scan(&n)
	if n < 1 || n > len(A) {
		return
	}

	for i = 0; i < n; i++ {
		fmt.Scan(&A[i])
	}

	fmt.Scan(&d)
	insertionSortPuluhan(&A, n)
	
	fmt.Print("Data setelah sorting:")
	for i = 0; i < n; i++ {
		fmt.Print(" ", A[i])
	}
	fmt.Println()

	fmt.Printf("Bilangan dengan digit puluhan %d: ", d)
	cariPuluhan(A, n, d)
}