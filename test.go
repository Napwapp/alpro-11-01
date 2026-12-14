package main
import "fmt"

const nMax = 100
type TabInt [nMax]int

// cariSeq mengembalikan indeks kecocokan pertama x pada T[0..n-1], atau -1.
func cariSeq(T TabInt, n, x int) int {
	i := 0
	for i < n {
		if T[i] == x {
			return i
		}
		i++
	}
	return -1
}

// irisan menyimpan nilai yang ada di A dan B ke H, mengikuti urutan A.
func irisan(A, B TabInt, nA, nB int, H *TabInt, nH *int) {
	*nH = 0
	for i := 0; i < nA; i++ {
		if cariSeq(B, nB, A[i]) != -1 {
			H[*nH] = A[i]
			*nH++
		}
	}
}

func main() {
	var A, B, H TabInt
	var nA, nB, nH int

	fmt.Scan(&nA)
	if nA < 0 || nA > nMax {
		fmt.Println("Jumlah elemen A harus 0 sampai", nMax)
		return
	}
	for i := 0; i < nA; i++ {
		fmt.Scan(&A[i])
	}

	fmt.Scan(&nB)
	if nB < 0 || nB > nMax {
		fmt.Println("Jumlah elemen B harus 0 sampai", nMax)
		return
	}
	for i := 0; i < nB; i++ {
		fmt.Scan(&B[i])
	}

	irisan(A, B, nA, nB, &H, &nH)

	if nH == 0 {
		fmt.Println("Irisan kosong")
	} else {
		for i := 0; i < nH; i++ {
			fmt.Print(H[i], " ")
		}
	}
}