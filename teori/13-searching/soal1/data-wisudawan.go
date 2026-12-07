package main

import "fmt"

const nMax int = 1000

type wisudawan struct {
	nama, nim string
	eprt      float64
	semester  int
	ipk       float64
}

type tabWisudawan [nMax]wisudawan

func bacaWisudawan(T *tabWisudawan, n *int) {
	*n = 0
	fmt.Scan(&T[*n].nim)

	for T[*n].nim != "none" && *n < nMax {
		fmt.Scan(&T[*n].nama, &T[*n].eprt, &T[*n].semester, &T[*n].ipk)
		*n = *n + 1

		fmt.Scan(&T[*n].nim)
	}
}

func eprtMax(T tabWisudawan, n int) float64 {
	max := T[0].eprt
	for i := 0; i < n; i++ {
		if T[i].eprt > max {
			max = T[i].eprt
		}
	}
	return max
}

func ipkMin(T tabWisudawan, n int) float64 {
	min := T[0].ipk
	for i := 0; i < n; i++ {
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
	var (
		T tabWisudawan
		n int
	)

	bacaWisudawan(&T, &n)

	eprtMax := eprtMax(T, n)
	ipkMin := ipkMin(T, n)
	avgSemester := avgSemester(T, n)

	fmt.Printf("EPRT Tertinggi: %.2f\n", eprtMax)
	fmt.Printf("IPK Terendah: %.2f\n", ipkMin)
	fmt.Printf("Rata-rata Semester: %.2f\n", avgSemester)
}
