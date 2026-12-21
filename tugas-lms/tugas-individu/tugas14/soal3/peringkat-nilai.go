package main
import "fmt"

const NMAX = 100
type mahasiswa struct {
	t string // nama
	u int // uts
	a int // uas
	g int // tugas
	akhir float64 // nilai akhir
}
type tabMhs [NMAX]mahasiswa

func hitungNilaiAkhir(u, a, g int) float64 {
	return float64(3*u+4*a+3*g) / 10.0
}

// Jika ada nilai akhir yang sama, yang ditempatkan lebih dulu adalah yang namanya lebih kecil secara alfabet
func urutkanLebihDulu(x, y mahasiswa) bool {
	if x.akhir != y.akhir {
		return x.akhir > y.akhir
	}
	return x.t < y.t
}

func insertionSort(T *tabMhs, n int) {
	var (
		i, j int
		temp mahasiswa
	)
	
	for i = 1; i < n; i++ {
		temp = T[i]
		j = i - 1
		for j >= 0 && urutkanLebihDulu(temp, T[j]) {
			T[j+1] = T[j]
			j--
		}
		T[j+1] = temp
	}
}

func main() {
	var (
		T tabMhs
		n, i int
	)

	fmt.Scan(&n)
	if n > NMAX {
		n = NMAX
	}

	for i = 0; i < n; i++ {
		fmt.Scan(&T[i].t, &T[i].u, &T[i].a, &T[i].g)
		T[i].akhir = hitungNilaiAkhir(T[i].u, T[i].a, T[i].g)
	}

	insertionSort(&T, n)

	fmt.Println()
	for i = 0; i < n; i++ {
		fmt.Println(T[i].t, T[i].akhir)
	}
}