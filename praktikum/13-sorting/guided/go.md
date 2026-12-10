# Modul Praktikum: Pengurutan (Insertion Sort) dan Pencarian (Binary Search)

## 1. Pendahuluan Materi

Dalam pemrograman dasar, pengolahan sekumpulan data pada *array* sering kali membutuhkan proses pengurutan dan pencarian yang efisien.

### A. Insertion Sort (Pengurutan Sisip)
*Insertion Sort* adalah algoritma pengurutan sederhana yang bekerja layaknya cara seseorang mengurutkan kartu di tangan. Algoritma ini membagi *array* menjadi dua bagian: bagian yang sudah terurut dan bagian yang belum terurut. Pada setiap iterasi (*pass*), satu elemen dari bagian yang belum terurut akan diambil dan disisipkan ke posisi yang tepat pada bagian yang sudah terurut dengan menggeser elemen-elemen yang lebih besar darinya.

### B. Binary Search (Pencarian Bagi Dua)
*Binary Search* adalah algoritma pencarian yang jauh lebih cepat dibandingkan pencarian beruntun (*Sequential Search*), dengan syarat utama **data di dalam *array* harus sudah dalam keadaan terurut**. Algoritma ini bekerja dengan membagi ruang pencarian menjadi dua bagian secara berulang:
1. Menentukan indeks tengah: $\text{tengah} = (\text{kiri} + \text{kanan}) / 2$.
2. Membandingkan nilai pada indeks tengah dengan nilai yang dicari ($x$).
3. Jika nilai tengah lebih kecil dari $x$, pencarian dilanjutkan ke bagian kanan ($\text{kiri} = \text{tengah} + 1$). Jika lebih besar, pencarian dilanjutkan ke bagian kiri ($\text{kanan} = \text{tengah} - 1$).
4. Proses berhenti ketika data ditemukan atau batas $\text{kiri} > \text{kanan}$.

---

## 2. Implementasi Kode (`urutcari.go`)

Berikut adalah implementasi program menggunakan bahasa Go yang disesuaikan dengan standar penulisan subprogram (`procedure` dan `function`) pada kelas praktikum:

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

---

## 3. Catatan Konteks Praktikum

* **Parameter `in`, `out`, dan `in/out`:** Parameter masukan saja (`in`) dilewatkan berdasarkan nilai (*pass by value*), sedangkan parameter keluaran (`out` / `in/out`) dilewatkan menggunakan pointer (`*arrInt` dan `*int`) agar perubahan nilai di dalam subprogram tersimpan ke pemanggilnya.
* **Struktur Kontrol Terstruktur:** Perulangan pada fungsi `binarySearch` menggunakan kondisi majemuk (`kiri <= kanan && ketemu == -1`) untuk menjaga aliran program tetap terstruktur tanpa menggunakan `break` atau `return` di tengah blok perulangan.# Modul Praktikum: Pengurutan (Insertion Sort) dan Pencarian (Binary Search)

## 1. Pendahuluan Materi

Dalam pemrograman dasar, pengolahan sekumpulan data pada *array* sering kali membutuhkan proses pengurutan dan pencarian yang efisien.

### A. Insertion Sort (Pengurutan Sisip)
*Insertion Sort* adalah algoritma pengurutan sederhana yang bekerja layaknya cara seseorang mengurutkan kartu di tangan. Algoritma ini membagi *array* menjadi dua bagian: bagian yang sudah terurut dan bagian yang belum terurut. Pada setiap iterasi (*pass*), satu elemen dari bagian yang belum terurut akan diambil dan disisipkan ke posisi yang tepat pada bagian yang sudah terurut dengan menggeser elemen-elemen yang lebih besar darinya.

### B. Binary Search (Pencarian Bagi Dua)
*Binary Search* adalah algoritma pencarian yang jauh lebih cepat dibandingkan pencarian beruntun (*Sequential Search*), dengan syarat utama **data di dalam *array* harus sudah dalam keadaan terurut**. Algoritma ini bekerja dengan membagi ruang pencarian menjadi dua bagian secara berulang:
1. Menentukan indeks tengah: $\text{tengah} = (\text{kiri} + \text{kanan}) / 2$.
2. Membandingkan nilai pada indeks tengah dengan nilai yang dicari ($x$).
3. Jika nilai tengah lebih kecil dari $x$, pencarian dilanjutkan ke bagian kanan ($\text{kiri} = \text{tengah} + 1$). Jika lebih besar, pencarian dilanjutkan ke bagian kiri ($\text{kanan} = \text{tengah} - 1$).
4. Proses berhenti ketika data ditemukan atau batas $\text{kiri} > \text{kanan}$.

---

## 2. Implementasi Kode (`urutcari.go`)

Berikut adalah implementasi program menggunakan bahasa Go yang disesuaikan dengan standar penulisan subprogram (`procedure` dan `function`) pada kelas praktikum:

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

---

## 3. Catatan Konteks Praktikum

* **Parameter `in`, `out`, dan `in/out`:** Parameter masukan saja (`in`) dilewatkan berdasarkan nilai (*pass by value*), sedangkan parameter keluaran (`out` / `in/out`) dilewatkan menggunakan pointer (`*arrInt` dan `*int`) agar perubahan nilai di dalam subprogram tersimpan ke pemanggilnya.
* **Struktur Kontrol Terstruktur:** Perulangan pada fungsi `binarySearch` menggunakan kondisi majemuk (`kiri <= kanan && ketemu == -1`) untuk menjaga aliran program tetap terstruktur tanpa menggunakan `break` atau `return` di tengah blok perulangan.