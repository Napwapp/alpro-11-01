# <h1 align="center">Laporan Praktikum Modul 13 - Searching & Sorting</h1>
<p align="center">Muhamad Nawaf Abduh - 109092630003</p>

## Dasar Teori
Dalam pemrosesan data dibutuhkan cara untuk menemukan suatu elemen dalam sekumpulan data atau menyusun data dalam urutan tertentu yang disebut Searching (Pencarian) dan Sorting (Pengurutan). Pencarian adalah proses untuk menemukan suatu nilai dalam sekumpulan data, sedangkan pengurutan adalah proses menyusun elemen dengan urutan tertentu, contohnya `Ascending` dan `Descending`.
- `Ascending` mengurutkan sekumpulan data dari bawah ke atas (menaik)
- `Descending` mengurutkan sekumpulan data dari atas ke bawah (menurun)

### Searching
Ada beberapa metode searching yang dapat digunakan menyesuaikan kasus dan kebutuhan aplikasi

#### 1. Sequential Search
`Sequential search` merupakan metode searching yang dilakukan dari data pertama hingga data terakhir secara berurutan dan satu per satu. Metode `Sequential search` biasanya akan berhenti ketika nilai yang dicari sudah ditemukan, walaupun ada elemen array yang tersisa.

Contoh studi kasus: 
```text
Kita membutuhkan suatu program untuk mencari nilai minimum dan nilai terbesar dari sekumpulan data pada suatu array. Untuk mencarinya, kita perlu membandingkan data pertama dengan data berikutnya hingga data terakhir.
```

Metode searching `sequential search` cocok digunakan untuk studi kasus tersebut karena metode ini akan membandingkan data pertama hingga data terakhir secara berurutan dan satu persatu.

Contoh program:
```go
func cariMinMax(T arr, n int) (int, int) {
	idxMin := 0
	idxMax := 0

	for i := 1; i < n; i++ {
		if T[i] < T[idxMin] {
			idxMin = i
		}

		if T[i] > T[idxMax] {
			idxMax = i
		}
	}

	return idxMin, idxMax
}
```
- `idxMin := 0` Mengasumsikan elemen pertama pada indeks ke-`0` sebagai nilai minimum awal dan menyimpan posisinya pada `idxMin`.
- `idxMax := 0` Mengasumsikan elemen pertama pada indeks ke-`0` sebagai nilai maksimum awal dan menyimpan posisinya pada `idxMax`.
- `for i := 1; i < n; i++ {...}` Melakukan perulangan untuk memeriksa elemen-elemen sisanya, mulai dari indeks ke-`1` hingga indeks ke-`n-1`. Indeks ke-`0` tidak diperiksa ulang karena sudah dijadikan nilai minimum dan maksimum awal.
- `if T[i] < T[idxMin] {idxMin = i}` Membandingkan nilai elemen pada indeks ke-`i` dengan nilai minimum yang tersimpan saat ini. Jika nilainya lebih kecil, indeks `i` disimpan sebagai indeks nilai minimum baru.
- `if T[i] > T[idxMax] {idxMax = i}` Membandingkan nilai elemen pada indeks ke-`i` dengan nilai maksimum yang tersimpan saat ini. Jika nilainya lebih besar, indeks `i` disimpan sebagai indeks nilai maksimum baru.
- `return idxMin, idxMax` Mengembalikan dua indeks hasil pencarian setelah seluruh elemen diperiksa: `idxMin` untuk nilai minimum dan `idxMax` untuk nilai maksimum.

#### 2. Binary Search
`Binary search` merupakan metode pencarian yang membagi ruang pencarian menjadi dua bagian secara berulang. Metode ini membandingkan nilai yang dicari dengan elemen pada indeks tengah, kemudian hanya melanjutkan pencarian pada bagian kiri atau kanan yang mungkin masih berisi nilai tersebut. Jika nilai yang dicari lebih kecil dari nilai pada elemen di tengah, pasti nilai yang dicari itu terletak dibagian kirinya. Sebaliknya, jika nilai yang dicari lebih besar, pasti nilai yang dicari itu terletak dibagian kanannya.

Metode `binary search` hanya dapat digunakan jika data pada array sudah terurut. Pada studi kasus pencarian nilai dalam array yang sudah terurut secara `ascending`, metode ini cocok digunakan karena pencarian dapat dilakukan lebih cepat dengan mengabaikan setengah bagian data pada setiap langkah.

Contoh program:
```go
// Function untuk mencari nilai x pada array A yang sudah terurut ascending
// Mengembalikan indeks jika ditemukan atau -1 jika tidak ada, serta menghitung jumlah langkah
func binarySearch(A arrInt, n, x int, langkah *int) int {
	var kiri, kanan, tengah, ketemu int

	kiri = 0
	kanan = n - 1
	ketemu = -1
	*langkah = 0

	for kiri <= kanan && ketemu == -1 {
		*langkah++
		tengah = (kiri + kanan) / 2

		if A[tengah] == x {
			ketemu = tengah
		} else if A[tengah] < x {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}

	return ketemu
}
```
- `kiri = 0` Menetapkan indeks paling kiri pada ruang pencarian sebagai batas awal pencarian.
- `kanan = n - 1` Menetapkan indeks paling kanan pada ruang pencarian sebagai batas akhir pencarian.
- `ketemu = -1` Menginisialisasi hasil pencarian dengan nilai `-1`, yang berarti data belum ditemukan.
- `*langkah = 0` Menginisialisasi jumlah langkah pencarian menjadi nol melalui pointer `langkah`.
- `for kiri <= kanan && ketemu == -1 {...}` Melakukan perulangan selama batas kiri masih kurang dari atau sama dengan batas kanan dan data yang dicari belum ditemukan.
- `*langkah++` Menambah jumlah langkah setiap kali perulangan memeriksa nilai pada indeks tengah.
- `tengah = (kiri + kanan) / 2` Menghitung indeks tengah dari rentang pencarian yang sedang diperiksa.
- `if A[tengah] == x {ketemu = tengah}` Jika nilai pada indeks tengah sama dengan nilai yang dicari, indeks tengah disimpan pada variabel `ketemu`.
- `else if A[tengah] < x {kiri = tengah + 1}` Jika nilai pada indeks tengah lebih kecil daripada nilai yang dicari, pencarian dilanjutkan pada bagian kanan dengan menggeser batas kiri.
- `else {kanan = tengah - 1}` Jika nilai pada indeks tengah lebih besar daripada nilai yang dicari, pencarian dilanjutkan pada bagian kiri dengan menggeser batas kanan.
- `return ketemu` Mengembalikan indeks data yang ditemukan atau nilai `-1` jika data tidak ditemukan dalam array.


### Sorting
Sorting merupakan proses menyusun atau mengurutkan sekumpulan data acak agar berada dalam urutan yang ditentukan. Contohnya seperti `ascending` (Menaik. Mengurutkan dari nilai terkecil ke terbesar) dan `descending` (Menurun. Mengurutkan dari nilai terbesar ke terkecil). Ada banyak metode sorting, namun pada praktikum modul 13 ini kita baru mempelajari `Insertion Sort` dan `Selection Sort` 

#### Insertion Sort
`Insertion sort` merupakan metode sorting yang mengurutkan data dengan menyisipkan setiap elemen ke posisi yang tepat pada bagian array yang sudah terurut. `Insertion sort` membagi array menjadi bagian yang sudah terurut dan bagian yang belum terurut.

Pada studi kasus sorting `ascending`, elemen pada indeks ke-`0` dianggap sudah terurut. Kemudian, setiap elemen berikutnya akan dibandingkan dan digeser ke posisi yang tepat pada bagian yang sudah terurut.

Cara kerja algoritmanya:
- Anggap elemen pertama (indeks 0) sudah terurut, lalu mulai dari elemen berikutnya (indeks 1).
- Simpan elemen yang sedang diproses di `temp`.
- Selama elemen sebelumnya lebih besar dari `temp`, geser elemen tersebut satu posisi ke kanan.
- Berhenti menggeser saat `i` mencapai 0 atau elemen sebelumnya tidak lebih besar dari `temp`, lalu letakkan `temp` pada posisi yang tersedia. Dengan begitu bagian array dari indeks 0 sampai `pass` menjadi terurut.
- Ulangi langkah tersebut untuk elemen berikutnya sampai seluruh elemen array selesai diproses.
- Jika posisinya sudah tepat (elemen sebelumnya sudah lebih kecil atau sama dengan `temp`), tidak ada elemen yang digeser. `temp` tetap berada di posisinya semula dan algoritma langsung lanjut ke elemen berikutnya.

Contoh program:
```go
// Procedure untuk mengurutkan array A[0..n-1] secara ascending (menaik)
func insertionSortAsc(A *arrInt, n int) {
	var pass, i, temp int

	for pass = 1; pass < n; pass++ {
		temp = A[pass]
		i = pass

		for i > 0 && A[i-1] > temp {
			A[i] = A[i-1]
			i--
		}

		A[i] = temp
	}
}
```
- `var pass, i, temp int`. variabel `pass` sebagai indeks elemen yang akan disisipkan, `i` sebagai posisi pergeseran, dan `temp` sebagai nilai sementara yang disimpan.
- `for pass = 1; pass < n; pass++ {...}` Melakukan perulangan mulai dari indeks ke-`1` hingga indeks ke-`n-1`. Tidak dimulai dari 0 karena indeks ke-0 dianggap sudah terurut.
- `temp = A[pass]` Menyimpan elemen pada indeks `pass` ke variabel `temp` sebelum elemen-elemen sebelumnya digeser.
- `i = pass` Mengatur posisi awal pergeseran sesuai dengan indeks elemen yang sedang diproses.
- `for i > 0 && A[i-1] > temp {...}` Melakukan perulangan selama `i` masih berada di dalam array dan nilai elemen sebelumnya lebih besar daripada `temp`. Perulangan ini untuk mencari posisi yang tepat bagi nilai `temp`.
- `A[i] = A[i-1]` Menggeser elemen sebelumnya satu posisi ke kanan; nilai ini bukan ditukar langsung karena sudah disimpan sementara di `temp`.
- `i--` Mengurangi nilai `i` untuk memeriksa elemen pada posisi sebelumnya.
- `A[i] = temp` Menempatkan nilai `temp` pada posisi `i`, yaitu posisi kosong yang tersisa setelah elemen-elemen yang lebih besar digeser ke kanan. Dengan begitu temp masuk ke tempat yang tepat.

#### Selection Sort
`Selection sort` merupakan metode sorting yang mengurutkan data dengan memilih nilai terkecil dari bagian array yang belum terurut, lalu menempatkannya di posisi berikutnya.

Cara kerja algoritmanya:
- Mulai dari indeks pertama yang belum terurut.
- Cari nilai terkecil dari indeks tersebut sampai akhir array.
- Tukar nilai terkecil itu dengan elemen pada indeks pertama yang belum terurut, lalu lanjutkan ke indeks berikutnya.

Contoh program:
```go
// Procedure untuk mengurutkan array A[0..n-1] secara menaik (ascending)
func selectionSortAsc(A *arrInt, n int) {
	var i, j, idxMin int

	for i = 0; i < n-1; i++ {
		idxMin = i
		for j = i + 1; j < n; j++ {
			if A[j] < A[idxMin] {
				idxMin = j
			}
		}

		A[i], A[idxMin] = A[idxMin], A[i]
	}
}
```
- `var i, j, idxMin int`. `i` sebagai posisi yang sedang diurutkan, `j` sebagai indeks untuk memeriksa sisa elemen, dan `idxMin` sebagai indeks nilai terkecil sementara.
- `for i = 0; i < n-1; i++ {...}` Mengulangi proses untuk posisi indeks ke-0 sampai n-2. Indeks terakhir tidak perlu diproses karena setelah n-1 elemen terkecil ditempatkan, elemen terakhir otomatis sudah pada posisinya sebagai yang terbesar.
- `idxMin = i` Menganggap elemen pada indeks `i` sebagai nilai terkecil sementara.
- `for j = i + 1; j < n; j++ {...}` Memeriksa elemen-elemen setelah indeks `i` untuk mencari nilai yang lebih kecil.
- `if A[j] < A[idxMin] {idxMin = j}` Memperbarui `idxMin` jika ditemukan nilai yang lebih kecil.
- `A[i], A[idxMin] = A[idxMin], A[i]` Menukar elemen pada indeks `i` dengan elemen terkecil yang ditemukan, sehingga posisi `i` sudah terurut.

Dan masih banyak lagi metode sorting lainnya...

## Guided 
### 1. urutcari.go
```go
package main
import "fmt"

// Deklarasi konstanta dan tipe bentukan array statis sesuai spesifikasi soal
const MAX int = 9999
type arrInt [MAX]int

func main() {
	var data arrInt
	var n, q, cari, indeks, langkah int

	// 1. Membaca banyaknya data (N) dan mengisi elemen array
	fmt.Scan(&n)
	inputData(&data, n)

	// 2. Mengurutkan array secara ascending menggunakan Insertion Sort
	insertionSortAsc(&data, n)

	// 3. Menampilkan hasil array yang sudah terurut
	printData(data, n)

	// 4. Membaca banyaknya pencarian (Q) dan melakukan Binary Search untuk tiap angka
	fmt.Scan(&q)
	for i := 0; i < q; i++ {
		fmt.Scan(&cari)
		indeks = binarySearch(data, n, cari, &langkah)

		if indeks != -1 {
			fmt.Printf("%d ditemukan pada indeks ke-%d (%d langkah)\n", cari, indeks, langkah)
		} else {
			fmt.Printf("%d tidak ditemukan (%d langkah)\n", cari, langkah)
		}
	}
}

// Procedure untuk membaca n buah bilangan bulat ke dalam array A
// Parameter A menggunakan pointer (*arrInt) karena bersifat in/out
func inputData(A *arrInt, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

// Procedure untuk menampilkan isi array A[0..n-1]
// Parameter A tanpa pointer karena hanya dibaca (in)
func printData(A arrInt, n int) {
	fmt.Print("Data terurut:")
	for i := 0; i < n; i++ {
		fmt.Printf(" %d", A[i])
	}
	fmt.Println()
}

// Procedure untuk mengurutkan array A[0..n-1] secara menaik (ascending)
func insertionSortAsc(A *arrInt, n int) {
	var pass, i, temp int

	// Mulai dari indeks ke-1 karena elemen indeks ke-0 dianggap sudah terurut
	for pass = 1; pass < n; pass++ {
		temp = A[pass] // Simpan nilai yang akan disisipkan
		i = pass

		// Geser elemen-elemen sebelumnya yang lebih besar dari temp ke kanan
		for i > 0 && A[i-1] > temp {
			A[i] = A[i-1]
			i--
		}

		// Tempatkan temp pada posisi yang tepat
		A[i] = temp
	}
}

// Function untuk mencari nilai x pada array A yang sudah terurut menaik
// Mengembalikan indeks ditemukan atau -1 jika tidak ada, serta menghitung jumlah langkah
func binarySearch(A arrInt, n, x int, langkah *int) int {
	var kiri, kanan, tengah, ketemu int

	kiri = 0
	kanan = n - 1
	ketemu = -1
	*langkah = 0 // Inisialisasi jumlah langkah pencarian

	// Pencarian berlanjut selama batas kiri <= kanan dan data belum ditemukan
	for kiri <= kanan && ketemu == -1 {
		*langkah++ // Tambah 1 langkah setiap menghitung dan membandingkan nilai tengah
		tengah = (kiri + kanan) / 2

		if A[tengah] == x {
			ketemu = tengah // Data ditemukan pada indeks tengah
		} else if A[tengah] < x {
			kiri = tengah + 1 // Cari di bagian kanan
		} else {
			kanan = tengah - 1 // Cari di bagian kiri
		}
	}

	return ketemu
}
```

#### Deskripsi
`urutcari.go` merupakan program untuk mengurutkan sejumlah bilangan secara `ascending` menggunakan metode sorting `insertion sort`, lalu mencari sejumlah `q` bilangan pada array yang sudah terurut menggunakan metode searching `binary search`.

Pertama program membaca `n` dan memanggil prosedur `inputData`
```go
fmt.Scan(&n)
inputData(&data, n)
```
Prosedur inputData:
```go
func inputData(A *arrInt, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}
```
membaca bilangan sebanyak `n` kali yang disimpan ke dalam array `arrInt` dengan kapasitas `MAX`.

```go
const MAX int = 9999
type arrInt [MAX]int
```

Selanjutnya program memanggil prosedur `insertionSortAsc()` untuk mengurutkan data secara `ascending` menggunakan metode `insertion sort`. 
```go
func insertionSortAsc(A *arrInt, n int) {
	var pass, i, temp int

	// Mulai dari indeks ke-1 karena elemen indeks ke-0 dianggap sudah terurut
	for pass = 1; pass < n; pass++ {
		temp = A[pass] // Simpan nilai yang akan disisipkan
		i = pass

		// Geser elemen-elemen sebelumnya yang lebih besar dari temp ke kanan
		for i > 0 && A[i-1] > temp {
			A[i] = A[i-1]
			i--
		}

		// Tempatkan temp pada posisi yang tepat
		A[i] = temp
	}
}
```

Lalu data yang telah selesai diurutkan tersebut ditampilkan menggunakan prosedur `printData(data, n)`
```go
printData(data, n)
```
Kemudian program membaca `q` untuk sebanyak `q`-kali pencarian. 
```go
fmt.Scan(&q)
```

Kemudian mengulang pencarian sebanyak `q` kali, nilai yang akan dicari dibaca di dalam variabel `cari`. Untuk setiap pencarian, nilai yang dicari disimpan di variabel `cari`, lalu dikirim ke fungsi `binarySearch()`.
```go
indeks = binarySearch(data, n, cari, &langkah)
```
Fungsi binarySearch:
```go
func binarySearch(A arrInt, n, x int, langkah *int) int {
	var kiri, kanan, tengah, ketemu int

	kiri = 0
	kanan = n - 1
	ketemu = -1
	*langkah = 0 // Inisialisasi jumlah langkah pencarian

	// Pencarian berlanjut selama batas kiri <= kanan dan data belum ditemukan
	for kiri <= kanan && ketemu == -1 {
		*langkah++ // Tambah 1 langkah setiap menghitung dan membandingkan nilai tengah
		tengah = (kiri + kanan) / 2

		if A[tengah] == x {
			ketemu = tengah // Data ditemukan pada indeks tengah
		} else if A[tengah] < x {
			kiri = tengah + 1 // Cari di bagian kanan
		} else {
			kanan = tengah - 1 // Cari di bagian kiri
		}
	}

	return ketemu
}
```
Fungsi ini membandingkan nilai yang dicari dengan elemen tengah pada rentang pencarian dan melanjutkan pencarian ke bagian kiri atau kanan. Parameter `langkah` dikirim menggunakan pointer agar jumlah langkah pencarian dapat diperbarui oleh fungsi. Jika ditemukan, fungsi mengembalikan indeksnya; jika tidak, fungsi mengembalikan `-1`. Program kemudian menampilkan hasil pencarian beserta jumlah langkahnya.
```go
indeks = binarySearch(data, n, cari, &langkah)
if indeks != -1 {
	fmt.Printf("%d ditemukan pada indeks ke-%d (%d langkah)\n", cari, indeks, langkah)
} else {
	fmt.Printf("%d tidak ditemukan (%d langkah)\n", cari, langkah)
}
```

## Unguided
### 1. penonton.go
```go
package main

import "fmt"

const NMAX = 100

type Penonton struct {
	ID         int
	NomorKursi int
	Nama       string
}

type arrPenonton [NMAX]Penonton

func selectionSortKursi(T *arrPenonton, n int) {
	for i := 0; i < n-1; i++ {
		idxMin := i
		for j := i + 1; j < n; j++ {
			if T[j].NomorKursi < T[idxMin].NomorKursi {
				idxMin = j
			}
		}
		T[i], T[idxMin] = T[idxMin], T[i] // swap
	}
}

func cariKursi(T arrPenonton, n, k int) int {
	left, right := 0, n-1
	for left <= right {
		mid := left + (right-left)/2
		if k < T[mid].NomorKursi {
			right = mid - 1
		} else if k > T[mid].NomorKursi {
			left = mid + 1
		} else {
			return mid
		}
	}
	return -1
}

func main() {
	var T arrPenonton
	var n, q int

	// 1. Semua masukan dibaca di awal
	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].ID, &T[i].Nama, &T[i].NomorKursi)
	}

	fmt.Scan(&q)
	k := make([]int, q)
	for i := 0; i < q; i++ {
		fmt.Scan(&k[i])
	}

	// 2. Baru diproses dan ditampilkan
	selectionSortKursi(&T, n)

	fmt.Println("=== DAFTAR PENONTON (URUT NOMOR KURSI) ===")
	for i := 0; i < n; i++ {
		fmt.Printf("Kursi %d: %s (ID %d)\n", T[i].NomorKursi, T[i].Nama, T[i].ID)
	}
	
	fmt.Println()
	fmt.Println("=== HASIL PENCARIAN ===")
	for _, k := range k {
		idx := cariKursi(T, n, k)
		if idx == -1 {
			fmt.Printf("Kursi %d kosong\n", k)
		} else {
			fmt.Printf("Kursi %d ditempati %s\n", k, T[idx].Nama)
		}
	}
}
```

#### Output
![Screenshot Output Unguided](/praktikum/13-searching-dan-sorting/unguided/output.png)

#### Deskripsi
`penonton.go` merupakan program untuk mengurutkan data penonton berdasarkan nomor kursi secara ascending menggunakan metode sorting `selection sort`, lalu menjawab apakah kursi `k` sudah ada yang menempati belum. Jika sudah program menampilkan informasi penonton yang menempati kursi. 
Data penonton terdiri dari: `ID`, `NomorKursi`, dan `Nama`.
```go
type Penonton struct {
	ID         int
	NomorKursi int
	Nama       string
}
```
dan data-datanya disimpan ke dalam array `arrPenonton` menampung hingga `NMAX` data.
```go
const NMAX = 100
...
type arrPenonton [NMAX]Penonton
```

Pertama, program membaca `n` kemudian sejumlah `n` data setiap penonton. 
```go
fmt.Scan(&n)
for i := 0; i < n; i++ {
	fmt.Scan(&T[i].ID, &T[i].Nama, &T[i].NomorKursi)
}
```

kemudian membaca jumlah pencarian `q` (berapa kursi yang ingin dicari) serta nomor-nomor kursi yang akan dicari.
```go
fmt.Scan(&q)
	k := make([]int, q)
	for i := 0; i < q; i++ {
		fmt.Scan(&k[i])
	}
```
deklarasi variabel `k` dengan kapasitas `q`. Variabel `k` ini untuk kursi-kursi yang akan dicari. Lalu program membaca `k` sebanyak `q` kali.

Prosedur `selectionSortKursi()` mengurutkan data secara ascending dengan menggunakan metode sorting `selection sort`.
```go
func selectionSortKursi(T *arrPenonton, n int) {
	for i := 0; i < n-1; i++ {
		idxMin := i
		for j := i + 1; j < n; j++ {
			if T[j].NomorKursi < T[idxMin].NomorKursi {
				idxMin = j
			}
		}
		T[i], T[idxMin] = T[idxMin], T[i] // swap
	}
}
```

Fungsi `cariKursi()` menggunakan metode searching `binary search` untuk mencari nomor kursi pada array yang sudah terurut. Fungsi membandingkan nomor yang dicari dengan nomor kursi di indeks tengah, lalu mempersempit pencarian ke bagian kiri atau kanan. Fungsi mengembalikan indeks penonton jika nomor kursi ditemukan atau `-1` jika tidak ditemukan. Program kemudian menampilkan nama penonton yang menempati kursi tersebut, atau pesan bahwa kursi kosong.

```go
idx := cariKursi(T, n, k)
if idx == -1 {
	fmt.Printf("Kursi %d kosong\n", k)
} else {
	fmt.Printf("Kursi %d ditempati %s\n", k, T[idx].Nama)
}
```

## Kesimpulan
Searching adalah proses mencari data tertentu dalam sekumpulan data, sedangkan sorting adalah proses mengurutkan data sesuai urutan yang ditentukan, contohnya seperti `ascending` (menaik) atau `descending` (menurun). Pada praktikum ini, metode searching yang dipelajari adalah `sequential search` dan `binary search`, sedangkan metode sorting yang dipelajari adalah `insertion sort` dan `selection sort`.

### Searching
`Sequential search` mencari data dengan memeriksa elemen array satu per satu secara berurutan. Pencarian dimulai dari elemen pertama dan berhenti jika data ditemukan atau seluruh elemen sudah diperiksa.

Cara kerja algoritmanya:
- Mulai dari indeks pertama.
- Bandingkan elemen pada indeks tersebut dengan nilai yang dicari.
- Jika belum cocok, lanjutkan ke indeks berikutnya sampai data ditemukan atau mencapai akhir array.

`Binary search` mencari data dengan membagi rentang pencarian menjadi dua secara berulang. Metode ini hanya dapat digunakan pada data yang sudah terurut.

Cara kerja algoritmanya:
- Tentukan batas kiri dan kanan dari rentang pencarian, lalu cari indeks tengahnya.
- Bandingkan nilai di indeks tengah dengan nilai yang dicari.
- Jika nilainya sama, pencarian selesai. Jika tidak, lanjutkan pencarian pada bagian yang mungkin berisi nilai tersebut. Jika yang dicari lebih kecil dari nilai tengah nya, pasti nilai yang dicari berada di bagian kiri dari nilai tengah nya. Sebaliknya, jika nilai yang dicari lebih besar, pasti nilai yang dicari berada di bagain kanan dari nilai tengahnya.
- Ulangi proses sampai data ditemukan atau rentang pencarian habis.

### Sorting
`Insertion sort` mengurutkan data dengan menyisipkan setiap elemen ke posisi yang tepat pada bagian array yang sudah terurut. Elemen pertama dianggap sudah terurut.

Cara kerja algoritmanya:
- Ambil elemen berikutnya (dari elemen yang sudah terurut) dan simpan sementara di `temp`.
- Geser ke kanan elemen-elemen sebelumnya yang lebih besar dari `temp`.
- Letakkan `temp` pada posisi yang tersedia, lalu lanjutkan ke elemen berikutnya.

`Selection sort` mengurutkan data dengan memilih nilai terkecil dari bagian array yang belum terurut, lalu menempatkannya pada posisi berikutnya.

Cara kerja algoritmanya:
- Mulai dari indeks pertama yang belum terurut.
- Cari nilai terkecil dari indeks tersebut sampai akhir array.
- Tukar nilai terkecil dengan elemen pada indeks pertama yang belum terurut, lalu lanjutkan ke indeks berikutnya.

## Referensi
#### 1. Modul 13 Algoritma Pemrograman (Praktikum) - Searching & Sorting