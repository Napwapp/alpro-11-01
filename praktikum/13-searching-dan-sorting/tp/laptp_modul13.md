# <h1 align="center">Tugas Pendahuluan Modul 13 - Searching dan Sorting</h1>
<p align="center">Muhamad Nawaf Abduh - 109092630003</p>

### 1. digitpuluhan.go
```go
package main
import "fmt"

type arrInt [100]int

func puluhan(x int) int {
	return (x / 10) % 10
}

func lebihKecil(a, b int) bool {
	pa, pb := puluhan(a), puluhan(b)
	if pa != pb {
		return pa < pb
	}
	return a < b
}

func insertionSortPuluhan(A *arrInt, n int) {
	var i, j, temp int

	for i = 1; i < n; i++ {
		temp = A[i]

		j = i - 1
		for j >= 0 && lebihKecil(temp, A[j]) {
			A[j+1] = A[j]
			j--
		}
		A[j+1] = temp
	}
}

func cariPuluhan(A arrInt, n, d int) {
	var (
		i int
		ketemu bool
	)

	ketemu = false
	for i = 0; i < n; i++ {
		if puluhan(A[i]) == d {
			if ketemu {
				fmt.Print(" ")
			}
			fmt.Print(A[i])
			ketemu = true
		}
	}
	if !ketemu {
		fmt.Print("tidak ada")
	}
	fmt.Println()
}

func main() {
	var A arrInt
	var n, d, i int

	fmt.Scan(&n)
	if n < 1 || n > len(A) {
		return
	}

	for i = 0; i < n; i++ {
		fmt.Scan(&A[i])
	}

	fmt.Scan(&d)
	insertionSortPuluhan(&A, n)
	
	fmt.Print("Data setelah sorting:")
	for i = 0; i < n; i++ {
		fmt.Print(" ", A[i])
	}
	fmt.Println()

	fmt.Printf("Bilangan dengan digit puluhan %d: ", d)
	cariPuluhan(A, n, d)
}
```

##### Output
![Screenshot output](/praktikum/13-searching-dan-sorting/tp/soal1/output.png)

#### Deskripsi
`digitpuluhan.go` Mencari digit puluhan berdasarkan `d` yang dimasukkan. 
```go
	fmt.Scan(&d)
```
Lalu mengurutkan digit puluhan secara `ascending` (dari puluhan terkecil ke puluhan terbesar) menggunakan metode sorting `Insertion sort`. 

```go
func insertionSortPuluhan(A *arrInt, n int) {
	var i, j, temp int

	for i = 1; i < n; i++ {
		temp = A[i]

		j = i - 1
		for j >= 0 && lebihKecil(temp, A[j]) {
			A[j+1] = A[j]
			j--
		}
		A[j+1] = temp
	}
}
```
Prosedur `insertionSortPuluhan` mengurutkan array `A` secara `ascending` (menaik) mulai dari indeks 1 hingga indeks terakhir (karena indeks 0 dianggap sudah terurut). Setiap elemen `A[i]` disimpan ke `temp`, lalu dibandingkan dengan elemen di kirinya (`j = i - 1`) menggunakan fungsi `lebihKecil(temp, A[j])`. Selama `j >= 0 && temp < A[j]`, elemen `A[j]` digeser ke kanan (`A[j+1] = A[j]`) dan `j--`. Setelah menemukan posisi yang pas, `temp` disisipkan ke `A[j+1]`.


Fungsi `lebihKecil` :
```go
func lebihKecil(a, b int) bool {
    pa, pb := puluhan(a), puluhan(b)
	if pa != pb {
        return pa < pb
	}
	return a < b
}
```
Jika terdapat dua bilangan dengan digit puluhan yang sama, bilangan diurutkan berdasarkan nilainya. `return a < b`

Terakhir, program menampilkan seluruh data pada array `A` yang sudah diurutkan melalui prosedur `insertionSortPuluhan`, lalu memanggil prosedur `cariPuluhan(A, n, d)` untuk mencari dan menampilkan bilangan yang digit puluhannya sama dengan `d`.
```go
fmt.Print("Data setelah sorting:")
for i = 0; i < n; i++ {
	fmt.Print(" ", A[i])
}
fmt.Println()

fmt.Printf("Bilangan dengan digit puluhan %d: ", d)
cariPuluhan(A, n, d)
```

Prosedur `cariPuluhan`:
```go
func cariPuluhan(A arrInt, n, d int) {
	var (
		i int
		ketemu bool
	)

	ketemu = false
	for i = 0; i < n; i++ {
		if puluhan(A[i]) == d {
			if ketemu {
				fmt.Print(" ")
			}
			fmt.Print(A[i])
			ketemu = true
		}
	}
	if !ketemu {
		fmt.Print("tidak ada")
	}
	fmt.Println()
}
```
Mencari `A[i]` yang digit puluhannya sama dengan `d` (`puluhan(A[i]) == d`), lalu mencetak `A[i]`-nya dan men-set variabel `ketemu` menjadi `true` (`ketemu = true`). Kondisi `if ketemu { fmt.Print(" ") }` supaya ada pemisah antara output terbaru dan output sebelumnya

### 2. lomba.go
```go
package main
import "fmt"

type Peserta struct {
	id, nama      string
	nilai, durasi int
}

type TabPeserta [100]Peserta

func selectionSortPeserta(T *TabPeserta, n int) {
	var (
		temp Peserta
		i, j, idx int
	)

	for i = 0; i < n-1; i++ {
		idx = i
		for j = i + 1; j < n; j++ {
			if T[j].nilai > T[idx].nilai || (T[j].nilai == T[idx].nilai && T[j].durasi < T[idx].durasi) {
				idx = j
			}
		}
		temp = T[i] 
		T[i] = T[idx]
		T[idx] = temp 
	}
}

func cariID(T TabPeserta, n int, id string) int {
	var i int

	for i = 0; i < n; i++ {
		if T[i].id == id {
			return i
		}
	}
	return -1
}

func main() {
	var (
		T TabPeserta
		n, i, idx int
		id string
	)

	fmt.Scan(&n)
	if n < 1 || n > len(T) {
		return
	}

	for i = 0; i < n; i++ {
		fmt.Scan(&T[i].id, &T[i].nama, &T[i].nilai, &T[i].durasi)
	}
	fmt.Scan(&id)

	selectionSortPeserta(&T, n)

	fmt.Println("Data setelah diurutkan:")
	for i = 0; i < n; i++ {
		fmt.Println(T[i].id, T[i].nama, T[i].nilai, T[i].durasi)
	}

	idx = cariID(T, n, id)
	if idx == -1 {
		fmt.Printf("Peserta dengan ID %s tidak ditemukan\n", id)
	} else {
		fmt.Printf("Peserta %s (%s) berada di peringkat ke-%d\n", T[idx].id, T[idx].nama, idx+1)
	}
}
```

##### Output
![Screenshot output](/praktikum/13-searching-dan-sorting/tp/soal2/output.png)

#### Deskripsi
`lomba.go` Mengurutkan data peserta lomba yang disimpan dalam array `TabPeserta`, lalu mencari posisi peringkat peserta berdasarkan `id` yang dimasukkan.
```go
	fmt.Scan(&id)
```
Program mengurutkan data peserta secara `descending` (dari nilai tertinggi ke nilai terendah) menggunakan metode sorting `Selection sort`.

```go
func selectionSortPeserta(T *TabPeserta, n int) {
	var (
		temp Peserta
		i, j, idx int
	)

	for i = 0; i < n-1; i++ {
		idx = i
		for j = i + 1; j < n; j++ {
			if T[j].nilai > T[idx].nilai || (T[j].nilai == T[idx].nilai && T[j].durasi < T[idx].durasi) {
				idx = j
			}
		}
		temp = T[i] 
		T[i] = T[idx]
		T[idx] = temp 
	}
}
```
Prosedur `selectionSortPeserta` menerapkan **selection sort** pada array `T`. Pada setiap iterasi, algoritma memilih peserta terbaik dari bagian array yang belum terurut, lalu menempatkannya di posisi berikutnya. Setelah putaran ke-`i`, indeks `0` sampai `i` sudah berisi peserta dengan urutan peringkat yang benar.

Perulangan luar menggunakan `i` dari indeks `0` sampai `n-2`. Pada iterasi awal, `idx = i` digunakan untuk menganggap peserta pada indeks ke-`i` tersebut sebagai yang terbaik `saat ini`. Perulangan dalam menggunakan `j` dari `i+1` sampai `n-1` untuk memeriksa peserta lain pada elemen yang belum terurut. Jika ditemukan peserta yang lebih baik, indeks `idx` diperbarui menjadi `j` saat ini. 
```go
if T[j].nilai > T[idx].nilai || (T[j].nilai == T[idx].nilai && T[j].durasi < T[idx].durasi) {
	idx = j
}
```
Setelah semua kandidat diperiksa, data pada `T[i]` dan `T[idx]` diswap dengan `temp`. Dengan ini program menempatkan peserta terbaik yang ditemukan ke indeks ke-`i`.

Pengkondisian di atas mencari peserta yang nilainya pada indeks-`j` lebih besar daripada nilai pada indeks-`idx`. Jika nilainya sama, program akan mengambil peserta dengan durasi lebih singkat.

Terakhir, program menampilkan seluruh data peserta pada array `T` yang sudah terurut, lalu memanggil fungsi `cariID(T, n, id)` untuk mencari peserta dengan `id` yang dicari dan menampilkan peringkatnya (`idx + 1`, karena indeks array dimulai dari `0`).
```go
fmt.Println("Data setelah diurutkan:")
for i = 0; i < n; i++ {
	fmt.Println(T[i].id, T[i].nama, T[i].nilai, T[i].durasi)
}

idx = cariID(T, n, id)
if idx == -1 {
	fmt.Printf("Peserta dengan ID %s tidak ditemukan\n", id)
} else {
	fmt.Printf("Peserta %s (%s) berada di peringkat ke-%d\n", T[idx].id, T[idx].nama, idx+1)
}
```

Fungsi `cariID`:
```go
func cariID(T TabPeserta, n int, id string) int {
	var i int

	for i = 0; i < n; i++ {
		if T[i].id == id {
			return i
		}
	}
	return -1
}
```
Mengecek setiap elemen `T[i]` dari indeks `0` sampai `n-1` untuk mencari `T[i].id == id`. Jika cocok, fungsi langsung mengembalikan indeks `i` agar bisa ditampilkan peringkatnya. Jika sampai akhir perulangan tidak ada yang cocok, fungsi mengembalikan `-1` sehingga program menampilkan pesan bahwa peserta dengan ID tersebut tidak ditemukan.

## Kesimpulan
Sorting merupakan proses menyusun data berdasarkan aturan tertentu agar data lebih teratur dan mudah diolah. Pada **insertion sort**, setiap elemen berikutnya diambil lalu disisipkan ke posisi yang tepat pada bagian array yang sudah terurut; pada program `digitpuluhan.go`, urutannya berdasarkan digit puluhan atau nilai bilangan jika (digit puluhannya sama), diurutkan secara `ascending` dari yang terkecil hingga terbesar.

Pada **Selection sort**, algoritma mencari nilai terbaik dari bagian array yang belum terurut, kemudian menukarnya ke indeks berikutnya; proses ini diulang sampai seluruh data terurut. Pada program `lomba.go`, peserta diurutkan secara `descending` (nilai tertinggi hingga nilai terendah) berdasarkan `nilai`, atau `durasi` yang lebih singkat ketika terdapat `nilai` yang sama. 

**Insertion sort** mengurutkan data dengan menyisipkan elemen ke posisi yang pas, sedangkan **selection sort** mengurutkan data dengan memilih lalu menukar elemen hingga semuanya terurut.