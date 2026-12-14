package main
import "fmt"

type tabInt [1000]int

func mengurutkan(A *tabInt, n int) {
	var pass, idx, i, temp int

	pass = 1
	for pass < n {
		idx = pass - 1
		i = pass
		for i < n {
			if A[idx] < A[i] {
				idx = i
			}

			i++
		}

		temp = A[pass-1]
		A[pass-1] = A[idx]
		A[idx] = temp
		pass++
	}

}


func main() {
	var A tabInt
	var n, i int

	fmt.Scan(&n)
	for i = 0; i < n; i++ {
		fmt.Scan(&A[i])
	}

	mengurutkan(&A, n)
	for i = 0; i < n; i++ {
		fmt.Print(A[i], " ")
	}
	fmt.Println()
}