package main
import "fmt"

const NMAX = 1000
type tabInt [NMAX]int

// Insertion sort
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

func cariModus(T tabInt, n int) int {
	var modus, freqModus, freq, i int

	modus = T[0]
	freqModus = 1
	freq = 1

	for i = 1; i < n; i++ {
		if T[i] == T[i-1] {
			freq++
		} else {
			freq = 1
		}
		if freq > freqModus {
			freqModus = freq
			modus = T[i]
		}
	}
	
	return modus
}

func main() {
	var T tabInt
	var n, i int

	fmt.Scan(&n)
	if n > NMAX {
		n = NMAX
	}
	for i = 0; i < n; i++ {
		fmt.Scan(&T[i])
	}

	if n > 0 {
		insertionSort(&T, n)
		fmt.Println(cariModus(T, n))
	}
}