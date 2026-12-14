package main
import "fmt"

const NMAX int = 2022

type student struct {
	name string
	gpa  float64
}

type tabMhs [NMAX]student

func urutkanIPK(A *tabMhs, n int) {
	var pass, idx, i int

	pass = 1
	for pass < n {
		idx = pass - 1
		i = pass
		for i < n {
			if A[idx].gpa > A[i].gpa {
				idx = i
			}

			i++
		}

		temp := A[pass-1]
		A[pass-1] = A[idx]
		A[idx] = temp
		pass++
	}
}

func main() {
	var (
		A tabMhs
		n int
	)

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i].name, &A[i].gpa)
	}

	urutkanIPK(&A, n)
	fmt.Println()
	for i := 0; i < n; i++ {
		fmt.Printf("%d. %s (IPK: %.2f)\n", i+1, A[i].name, A[i].gpa)
	}
}
