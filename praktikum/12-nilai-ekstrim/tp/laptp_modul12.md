# <h1 align="center">Tugas Pendahuluan Modul 12 - Find Min Max</h1>
<p align="center">Muhamad Nawaf Abduh - 109092630003</p>

### 1. digit-puluhan.go
```go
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
```

##### Output
![Screenshot output](/praktikum/12-pencarian-nilai-ekstrim/tp/soal1/output.png)

#### Deskripsi
`digit-puluhan.go` Merupakan program untuk mencari bilangan puluhan terbesar dan terkecil dari sejumlah n bilangan yang dimasukkan. Contoh: salah satu bilangan yang dimasukkan adalah `2026` maka bilangan puluhannya `26`. Fungsi `idxPuluhanMax()` digunakan untuk mencari puluhan terbesar nya, dan fungsi `idxMinPuluhan()` digunakan untuk mencari puluhan terkecil nya. Algoritma nya cukup simpel, pertama kita menginisialisasi variabel untuk menyimpan nilai terbesar dan terkecil nya dengan elemen pertama pada array lalu membandingkannya dengan elemen array berikutnya, jika lebih besar maka `idx` diperbarui supaya kita bisa mengakses elemen digit puluhan terbesarnya, begitu pula untuk puluhan terkecil. Jika digit puluhan yang dibandingkannya sama, untuk maksimum dipilih dari bilangan yang memiliki nilai yang lebih tinggi dan untuk minimum dipilih bilangan yang memiliki nilai yang lebih kecil.

```go
if puluhan(A[i]) > puluhan(A[idx]) ||
	(puluhan(A[i]) == puluhan(A[idx]) && A[i] > A[idx]) {
	idx = i // Menyimpan
}

if puluhan(A[i]) < puluhan(A[idx]) ||
	(puluhan(A[i]) == puluhan(A[idx]) && A[i] < A[idx]) {
	idx = i
}
```

### 2. lomba.go
```go
package main
import "fmt"

const NMAX int = 100
type Peserta struct {
	id, nama string
	nilai    int
	durasi   int
}

type TabPeserta [NMAX]Peserta

func idxTerbaik(T TabPeserta, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if T[i].nilai > T[idx].nilai ||
			(T[i].nilai == T[idx].nilai && T[i].durasi < T[idx].durasi) {
			idx = i
		}
	}
	return idx
}

func idxTerendah(T TabPeserta, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if T[i].nilai < T[idx].nilai ||
			(T[i].nilai == T[idx].nilai && T[i].durasi > T[idx].durasi) {
			idx = i
		}
	}
	return idx
}

func diAtasRata(T TabPeserta, n int) int {
	total := 0
	for i := 0; i < n; i++ {
		total += T[i].nilai
	}
	count := 0
	for i := 0; i < n; i++ {
		if T[i].nilai*n > total {
			count++
		}
	}
	return count
}

func main() {
	var T TabPeserta
	var n int

	fmt.Scan(&n)
	for i := 0; i < n && i < NMAX; i++ {
		fmt.Scan(&T[i].id, &T[i].nama, &T[i].nilai, &T[i].durasi)
	}

	best := idxTerbaik(T, n)
	lowest := idxTerendah(T, n)

	fmt.Println("Peserta terbaik:", T[best].id, T[best].nama, T[best].nilai, T[best].durasi)
	fmt.Println("Peserta dengan nilai terendah:", T[lowest].id, T[lowest].nama, T[lowest].nilai, T[lowest].durasi)
	fmt.Println("Jumlah peserta di atas rata-rata:", diAtasRata(T, n))
}
```

##### Output
![Screenshot output](/praktikum/12-pencarian-nilai-ekstrim/tp/soal2/output.png)

#### Deskripsi
`lomba.go` merupakan program untuk mencari peserta dengan nilai tertinggi dan terendah, serta menghitung jumlah peserta yang nilainya di atas rata-rata. Fungsi `idxTerbaik()` dan `idxTerendah()` digunakan untuk mencari nilai terbaik dan terendah nya. Seperti sebelumnya, nilai dari elemen array pertama dibandingkan dengan yg berikutnya (indeks 0 dengan 1) dan berlanjut hingga selesai. Jika nilainya lebih tinggi atau lebih rendah, indeks pilihan (`idx`) diperbarui dengan `i`. Jika nilai terbesar atau terkecil nya sama, peserta dengan durasi lebih singkat dipilih sebagai peserta terbaik, sedangkan untuk yang terendah, dipilih dari peserta yang durasi nya lebih lama. 
```go
if T[i].nilai > T[idx].nilai ||
	(T[i].nilai == T[idx].nilai && T[i].durasi < T[idx].durasi) {
	idx = i
}

if T[i].nilai < T[idx].nilai ||
	(T[i].nilai == T[idx].nilai && T[i].durasi > T[idx].durasi) {
	idx = i
}
```
Fungsi `diAtasRata()` menghitung nilai rata-rata dari semua peserta dan menghitung jumlah peserta dengan nilai di atas rata-rata.
```go
func diAtasRata(T TabPeserta, n int) int {
	total := 0
	for i := 0; i < n; i++ {
		total += T[i].nilai
	}
	count := 0
	for i := 0; i < n; i++ {
		if T[i].nilai*n > total {
			count++
		}
	}
	return count
}
```
## Kesimpulan
Untuk mencari nilai min dan max dari sekumpulan data di dalam array kita bisa menggunakan salah satu algoritma yang cukup simpel, yaitu:
- Data pada indeks 0 array (data pertama) dijadikan sebagai min dan max nya
- Bandingkan dengan data pada indeks-indeks berikutnya
- Jika data yang dibandingkan memenuhi kriteria min atau max, perbarui dan simpan indeks pilihan nya.