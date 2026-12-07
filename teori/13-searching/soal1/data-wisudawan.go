package main

import "fmt"

const nMax int = 1000

type wisudawan struct {
	nama, nim string
	eprt      int
	semester  int
	ipk       float64
}

type tabWisudawan [nMax]wisudawan

func isiData(T *tabWisudawan, n *int) {
	var nim string
	*n = 0
	fmt.Scan(&nim)
	for nim != "none" && *n < nMax {
		T[*n].nim = nim
		fmt.Scan(&T[*n].nama, &T[*n].eprt, &T[*n].semester, &T[*n].ipk)
		*n = *n + 1
		if *n < nMax {
			fmt.Scan(&nim)
		}
	}
}

func eprtMax(T tabWisudawan, n int) int {
	max := T[0].eprt
	for i := 1; i < n; i++ {
		if T[i].eprt > max {
			max = T[i].eprt
		}
	}
	return max
}

func ipkMin(T tabWisudawan, n int) float64 {
	min := T[0].ipk
	for i := 1; i < n; i++ {
		if T[i].ipk < min {
			min = T[i].ipk
		}
	}
	return min
}

func avgSemester(T tabWisudawan, n int) float64 {
	var total int
	for i := 0; i < n; i++ {
		total += T[i].semester
	}
	return float64(total) / float64(n)
}

func main() {
	var T tabWisudawan
	var n int

	isiData(&T, &n)

	if n == 0 {
		fmt.Println("Tidak ada data")
	} else {
		fmt.Println("EPRT Tertinggi:", eprtMax(T, n))
		fmt.Printf("IPK Terendah: %.2f\n", ipkMin(T, n))
		fmt.Printf("Rata-rata Semester: %.2f\n", avgSemester(T, n))
	}
}
