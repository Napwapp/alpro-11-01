package main

import "fmt"

type pembalap struct {
	nama string
	waktuLap float64
	topSpeed, pitStop, poin int

}

type tabPembalap [100]pembalap

func cariEkstrim(T tabPembalap, n int) (namaMax, namaMin string, tercepat pembalap) {
	iMax, iMin, iCepat := 0, 0, 0

	for i := 1; i < n; i++ {
		if T[i].topSpeed > T[iMax].topSpeed {
			iMax = i
		}
		if T[i].topSpeed < T[iMin].topSpeed {
			iMin = i
		}
		if T[i].waktuLap < T[iCepat].waktuLap {
			iCepat = i
		}
	}

	return T[iMax].nama, T[iMin].nama, T[iCepat]
}

func main() {
	var data tabPembalap
	var n int

	fmt.Scan(&n)

	if n == 0 {
		fmt.Println("Data kosong")
		return
	}

	for i := 0; i < n; i++ {
		fmt.Scan(&data[i].nama, &data[i].waktuLap, &data[i].topSpeed, &data[i].pitStop, &data[i].poin)
	}
	
	fmt.Println()
	namaMax, namaMin, cepat := cariEkstrim(data, n)

	fmt.Println(namaMax)
	fmt.Println(namaMin)
	fmt.Printf("%s %.2f %d %d %d\n", cepat.nama, cepat.waktuLap, cepat.topSpeed, cepat.pitStop, cepat.poin)
}