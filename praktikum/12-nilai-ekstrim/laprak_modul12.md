# <h1 align="center">Laporan Praktikum Modul 12 - Pencarian Nilai Ekstrim</h1>
<p align="center">Muhamad Nawaf Abduh - 109092630003</p>

## Dasar Teori
### Menemukan Nilai Min atau Max pada Array Go Menggunakan Algoritma Sekuensial
Kita mencari nilai min dan max pada array untuk menemukan data dengan nilai terkecil dan terbesar menggunakan algoritma sekuensial. Untuk mencari kedua nilai tersebut, setiap elemen pada array dibandingkan secara berurutan (sekuensial). Algoritma ini sekuensial, karena proses pencarian dilakukan satu per satu mulai dari elemen pertama sampai elemen terakhir.

Contoh program: 
```go
	min := 0
	max := 0

	for i := 1; i < n; i++ {
		if data[i] < data[min] {
			min = i
		}
		if data[i] > data[max] {
			max = i
		}
	}

    fmt.Println(data[min])
    fmt.Println(data[max])
```
- Inisialisasi awal `min = 0` dan `max = 0`
- Bandingkan data pertama tersebut (elemen dengan index 0) dengan elemen kedua hingga elemen terakhir menggunakan perulangan
```go
if data[i] < data[min] {
    min = i
}
```
dan 
```go
if data[i] > data[max] {
    max = i
}
```

jika elemen ke `i` < nilai `min/max` maka nilai `min/max` diperbarui dengan nilai `i` yang sekarang.
- Setelah selesai dibandingkan semuanya hingga ke elemen terakhir, kita akan dapat nilai min/max nya

## Guided 
### 1. minmax.go
```go
package main
import "fmt"

const MAX = 9999
type arrInt [MAX]int

func inputData(A *arrInt, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

func printData(A arrInt, n int) {
	fmt.Println("Data:")
	for i := 0; i < n; i++ {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Print(A[i])
	}
	fmt.Println()
}

func idxMin(A arrInt, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if A[i] < A[idx] {
			idx = i
		}
	}
	return idx
}

func idxMax(A arrInt, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if A[i] > A[idx] {
			idx = i
		}
	}
	return idx
}

func keduaTerkecil(A arrInt, n int, min int, ada *bool, nilai *int) {
	*ada = false
	for i := 0; i < n; i++ {
		if A[i] > min {
			if !*ada || A[i] < *nilai {
				*nilai = A[i]
				*ada = true
			}
		}
	}
}

func keduaTerbesar(A arrInt, n int, maks int, ada *bool, nilai *int) {
	*ada = false
	for i := 0; i < n; i++ {
		if A[i] < maks {
			if !*ada || A[i] > *nilai {
				*nilai = A[i]
				*ada = true
			}
		}
	}
}

func main() {
	var n int
	var A arrInt

	fmt.Scan(&n)
	if n < 1 || n > MAX {
		return
	}

	inputData(&A, n)
	printData(A, n)

	minIdx := idxMin(A, n)
	maxIdx := idxMax(A, n)
	minVal := A[minIdx]
	maxVal := A[maxIdx]

	fmt.Printf("Nilai terkecil: %d (indeks ke-%d)\n", minVal, minIdx)
	fmt.Printf("Nilai terbesar: %d (indeks ke-%d)\n", maxVal, maxIdx)

	var adaKeduaMin, adaKeduaMax bool
	var keduaMin, keduaMax int

	keduaTerkecil(A, n, minVal, &adaKeduaMin, &keduaMin)
	if adaKeduaMin {
		fmt.Printf("Terkecil kedua: %d\n", keduaMin)
	} else {
		fmt.Println("Terkecil kedua: tidak ada")
	}

	keduaTerbesar(A, n, maxVal, &adaKeduaMax, &keduaMax)
	if adaKeduaMax {
		fmt.Printf("Terbesar kedua: %d\n", keduaMax)
	} else {
		fmt.Println("Terbesar kedua: tidak ada")
	}
}
```

#### Deskripsi
`minmax.go` merupakan program untuk mencari nilai terkecil, terbesar, kedua terkecil, dan kedua terbesar dari sejumlah `n` data yang tersimpan di dalam array `arrInt`. Pertama program membaca `n` (dengan validasi `1 <= n <= MAX`), mengisi sejumlah `n` data ke array menggunakan prosedur `inputData()`, lalu menampilkan datanya lewat `printData()`.

Fungsi `idxMin()` dan `idxMax()` digunakan untuk mencari indeks nilai terkecil dan terbesarnya. Pertama `idx` diinisialisasi dengan indeks `0` (elemen pertama), lalu dibandingkan satu per satu dengan elemen berikutnya hingga elemen terakhir (`n-1`). Jika elemen ke-`i` lebih kecil atau lebih besar dari elemen ke-`idx`, maka nilai `idx` diperbarui dengan `i` sehingga nilai beserta indeksnya bisa langsung ditampilkan.
```go
if A[i] < A[idx] {
	idx = i
}

if A[i] > A[idx] {
	idx = i
}
```
Nilai `idx` yang di return dari fungsi `idxMin`  disimpan ke dalam `minIdx`, sedangkan `idxMax` disimpan ke dalam `maxIdx`.
```go
minIdx := idxMin(A, n)
maxIdx := idxMax(A, n)
minVal := A[minIdx]
maxVal := A[maxIdx]
```

Selanjutnya, prosedur `keduaTerkecil()` mencari nilai kedua terkecil sedangkan `keduaTerbesar()` mencari nilai kedua terbesar.

```go
keduaTerkecil(A, n, minVal, &adaKeduaMin, &keduaMin)
if adaKeduaMin {
	fmt.Printf("Terkecil kedua: %d\n", keduaMin)
} else {
	fmt.Println("Terkecil kedua: tidak ada")
}

keduaTerbesar(A, n, maxVal, &adaKeduaMax, &keduaMax)
if adaKeduaMax {
	fmt.Printf("Terbesar kedua: %d\n", keduaMax)
} else {
	fmt.Println("Terbesar kedua: tidak ada")
}
```
Prosedur `keduaTerkecil` memakai `minVal` sebagai batas bawah (nilai terkecil), sedangkan `keduaTerbesar` memakai `maxVal` sebagai batas atas (terbesar).

Nilai terkecil kedua harus lebih besar dari nilai terkecil nya. `keduaTerkecil` hanya membandingkan elemen ke-`i` yang nilai nya lebih besar dari `min`. Di awal, `*ada = false` dan `*nilai = 0` oleh karena itu kondisi `A[i] > *nilai` tidak akan pernah terpenuhi apabila tidak ada `!*ada || ...` (`true || false`) yang membuat blok kode di dalam kondisi tersebut dapat dijalankan. Lalu `*nilai` diisi dengan elemen ke-`i` (`*nilai = A[i]`) dan `*ada = true`. 

Algoritma diprosedur `keduaTerbesar` pun sama saja, bedanya `keduaTerbesar` membandingkan elemen ke-`i` yang nilai nya lebih kecil dari nilai terbesar nya.

- Jika prosedur `keduaTerkecil` tidak ada (saat pointer `*ada = false`)  program menampilkan "Terkecil kedua: tidak ada"
```go
fmt.Println("Terkecil kedua: tidak ada")
```
- Jika prosedur `keduaTerbesar` tidak ada (saat pointer `*ada = false`) program menampilkan "Terbesar kedua: tidak ada"
```go
fmt.Println("Terbesar kedua: tidak ada"){}
```

## Unguided
### 1. penonton.go
```go
package main
import "fmt"

const NMAX int = 100

type Penonton struct {
	ID, Nomorkursi int
	Nama           string
}

type arrPenonton [NMAX]Penonton

func idxGanjilMin(T arrPenonton, n int) int {
	idx := -1
	for i := 0; i < n; i++ {
		if T[i].Nomorkursi%2 != 0 && (idx == -1 || T[i].Nomorkursi < T[idx].Nomorkursi) {
			idx = i
		}
	}
	return idx
}

func idxGenapMax(T arrPenonton, n int) int {
	idx := -1
	for i := 0; i < n; i++ {
		if T[i].Nomorkursi%2 == 0 && (idx == -1 || T[i].Nomorkursi > T[idx].Nomorkursi) {
			idx = i
		}
	}
	return idx
}

func cetakPenonton(p Penonton) {
	fmt.Printf("ID: %d | Nama: %s | Kursi: %d\n", p.ID, p.Nama, p.Nomorkursi)
}

func main() {
	var (
		T arrPenonton
		n int
	)

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].ID, &T[i].Nama, &T[i].Nomorkursi)
	}

	ganjil := idxGanjilMin(T, n)
	genap := idxGenapMax(T, n)

	fmt.Println()
	
	fmt.Println("=== KURSI GANJIL (NOMOR TERKECIL) ===")
	if ganjil == -1 {
		fmt.Println("Tidak ada penonton kursi ganjil")
	} else {
		cetakPenonton(T[ganjil])
	}

	fmt.Println("=== KURSI GENAP (NOMOR TERBESAR) ===")
	if genap == -1 {
		fmt.Println("Tidak ada penonton kursi genap")
	} else {
		cetakPenonton(T[genap])
	}
}
```

#### Output
![Screenshot Output Unguided](/praktikum/12-pencarian-nilai-ekstrim/unguided/output.png)

#### Deskripsi
`penonton.go` Merupakan program yang mencari nilai terkecil untuk nomor kursi yang merupakan bilangan ganjil dan nilai terbesar untuk nomor kursi yang merupakan bilangan genap. 

1. Pertama kita memasukkan `n`, lalu sejumlah `n` elemen yang tiap elemennya berisi data-data berikut:
- `ID`
- `Nama`
- `Nomorkursi`
kemudian data nya disimpan dalam array `T` yang bertipe `arrPenonton`
```go
type Penonton struct {
	ID, Nomorkursi int
	Nama           string
}

type arrPenonton [NMAX]Penonton
```

```go
func main() {
	var (
		T arrPenonton
		n int
	)

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].ID, &T[i].Nama, &T[i].Nomorkursi)
	}
...
}
```

2. Kemudian memanggil fungsi `idxGanjilMin` dan `idxGenapMax`. Kedua fungsi ini akan mereturn variabel `idx` oleh karena itu fungsi `idxGanjilMin` diinisialisasi ke dalam variabel `ganjil` sedangkan `idxGenapMax` ke dalam variabel `genap`
```go
ganjil := idxGanjilMin(T, n)
genap := idxGenapMax(T, n)
```
variabel `ganjil` dan `genap` ini akan menyimpan nilai idx yang di return dari masing-masing fungsi

Fungsi `idxGanjilMin`
```go
func idxGanjilMin(T arrPenonton, n int) int {
	idx := -1
	for i := 0; i < n; i++ {
		if T[i].Nomorkursi%2 != 0 && (idx == -1 || T[i].Nomorkursi < T[idx].Nomorkursi) {
			idx = i
		}
	}
	return idx
}
```
- Inisialisasi variabel, `idx := -1` sebagai penanda awal bahwa belum ada nomor kursi ganjil yang ditemukan (karena indeks array dimulai dari `0`, tidak ada negatif).
- Mengecek setiap elemen secara berulang dari elemen pertama hingga elemen ke-`n` (elemen terakhir). `T[i].Nomorkursi%2 != 0` mengambil nomor kursi ganjil.
- Jika ganjil dan belum ada data pembanding (`idx == -1`) atau `T[i].Nomorkursi < T[idx].Nomorkursi`, maka `idx` diperbarui dengan nilai `i` saat ini. Di akhir, fungsi akan mereturn `idx`.

Fungsi `idxGenapMax`
```go
func idxGenapMax(T arrPenonton, n int) int {
	idx := -1
	for i := 0; i < n; i++ {
		if T[i].Nomorkursi%2 == 0 && (idx == -1 || T[i].Nomorkursi > T[idx].Nomorkursi) {
			idx = i
		}
	}
	return idx
}
```
Algoritma pencarian nya sama saja seperti fungsi `idxGanjilMin` dengan menginisialisasi `idx := -1` di awal, lalu mengulang pengecekan dari elemen pertama hingga ke-`n`, dan di akhir fungsi akan mereturn `idx`. Bedanya hanya kondisinya saja, karena yang dicari adalah bilangan genap dan yang terbesar, kondisi `T[i].Nomorkursi%2 == 0` untuk hanya mengambil nomor kursi yang merupakan bilangan genap dan `(idx == -1 || T[i].Nomorkursi > T[idx].Nomorkursi)` nomor kursi mana yang terbesar

3. Lalu terakhir program menampilkan data nomor kursi ganjil dengan nomor terkecil dan nomor kursi genap dengan nomor terbesar
```go
fmt.Println("=== KURSI GANJIL (NOMOR TERKECIL) ===")
if ganjil == -1 {
	fmt.Println("Tidak ada penonton kursi ganjil")
} else {
	cetakPenonton(T[ganjil])
}

fmt.Println("=== KURSI GENAP (NOMOR TERBESAR) ===")
if genap == -1 {
	fmt.Println("Tidak ada penonton kursi genap")
} else {
	cetakPenonton(T[genap])
}
```
- Jika nilai `ganjil == -1` maka tampilkan "Tidak ada penonton kursi ganjil"
```go
if ganjil == -1 {
	fmt.Println("Tidak ada penonton kursi ganjil")
}
```
- Jika nilai `genap == -1` maka tampilkan "Tidak ada penonton kursi genap"
```go
if genap == -1 {
	fmt.Println("Tidak ada penonton kursi genap")
}
```

Jika `ganjil` atau `genap` nya bukan -1, data nya akan ditampilkan menggunakan prosedur `cetakPenonton`
```go
else {
	cetakPenonton(T[ganjil])
}
```
```go
else {
	cetakPenonton(T[genap])
}
```

Fungsi `cetakPenonton`
```go
cetakPenonton(p Penonton) {
fmt.Printf("ID: %d | Nama: %s | Kursi: %d\n", p.ID, p.Nama, p.Nomorkursi)
}
```
Ini akan menampilkan data pada array `T` indeks ke-`ganjil` atau `genap` (nilai dari `ganjil` atau `genap` dihasilkan dari `idx` yang direturn melalui function subprogram nya masing-masing) Yaitu:
`ID`, `Nama`, dan `Nomorkursi`

## Kesimpulan
Kesimpulannya, kita bisa membuat program pencarian nilai ekstrim (terkecil/terbesar) dari sebuah array menggunakan algoritma sekuensial dengan cara:
1. `Inisialisasi awal`: Menjadikan elemen pertama (indeks ke-`0`) sebagai nilai ekstrim sementara di awal.
2. `Validasi/pengecekan sekuensial`: Membandingkan nilai ekstrim tersebut secara berurutan mulai dari elemen ke-2 (indeks ke-1) hingga elemen ke-`n` atau elemen terakhir, lalu memperbarui nilainya jika ditemukan elemen yang memenuhi kriteria (lebih kecil atau lebih besar).
3. `Hasil akhir`: Setelah semua elemen selesai dicek, nilai ekstrim yang tersimpan merupakan hasil akhirnya.

## Referensi
#### 1. Modul 12 Algoritma Pemrograman (Praktikum) - Pencarian Nilai Ekstrim