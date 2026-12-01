# <h1 align="center">Laporan Praktikum Modul 11 - Tipe Bentukan & Array</h1>
<p align="center">Muhamad Nawaf Abduh - 109092630003</p>

## Dasar Teori
### 1. Tipe Bentukan atau Alias
Tipe Bentukan atau alias merupakan tipe bentukan yang dimana kita mendefinisikan tipe data baru dari tipe data yang sudah ada di Golang menggunakan kata kunci `type`. Contoh:
```go
type bilangan int
```
`bilangan` mewakili tipe data `int`. Dengan hal tersebut kita dapat mendeklarasikan sebuah variabel dengan tipe data `bilangan`, misal:
```go
var a,b bilangan
```
tipe data `int` sudah kita aliaskan menjadi tipe data `bilangan` sehingga dapat digunakan untuk mendefinisikan tipe data pada deklarasi variabel. Fungsi tipe data alias ini supaya tipe data nya lebih ringkas, lebih mudah diingat, lebih familiar.

### 2. Struct
`Struct` mengelompokkan beberapa variabel yang biasa disebut `field` menjadi satu kesatuan. Struct dideklarasikan menggunakan kata kunci type, nama structure nya, dan struct:
```go
type Mahasiswa struct {
    nama,jurusan string
    nim int
}
```
yang di dalam blok kode struct Mahasiswa tersebut adalah yang disebut `field`.

#### Mengakses Struct
Kita dapat mengakses `field` di dalam `struct` dengan cara menggunakan operator `.`
```go
type Mahasiswa struct {
    nama,jurusan string
    nim int
}

func main() {
    var mhs1 Mahasiswa

    fmt.Scan(&mhs1.nama, &mhs1.jurusan, &mhs1.nim)
    fmt.Print(mhs1.nama, mhs1.jurusan, mhs1.nim)
}
```
- Mendeklarasikan variabel yang menggunakan tipe data `struct` yang telah dibuat
- Gunakan operator `.` lalu nama `field` untuk mengakses suatu `field` di `struct`nya.

### 3. Array
Array merupakan kumpulan elemen dengan tipe data yang sama yang disimpan dalam satu variabel. Array disimpan berurutan dan array dapat diakses menggunakan indeks secara berurutan. 

Mengakses array:
```go
var arr = [5]int {1,2,3,4,5}

fmt.Println(arr[0]) // Output: 1
fmt.Println(arr[1]) // Output: 2
```
Urutan indeks dimulai dari 0, contoh [0,1,2,3,4] indeks ke 0 merupakan data pertama indeks ke 1 merupakan data ke 2, dan seterusnya. Array di Golang, memiliki ukuran/kapasitas array yang tetap (fixed). Jadi, saat mendeklarasikan sebuah variabel yang bertipe array, kita harus mendefinisikan kapasitas array nya. Dan setelahnya,kita tidak bisa mengubah kapasitasnya secara langsung.

#### Array Statis
Array yang jumlah elemennya tetap dan tidak dapat diubah. Kapasitas arraynya ditulis langsung di dalam kurung siku `[n]TipeData`. Contoh:
```go
var arr[5]int
```
Mendeklarasikan variabel array `arr` yang memiliki kapasitas 5 elemen [0,1,2,3,4] bertipe `int`
#### Array 2D (2 Dimensi)
Merupakan array yang memiliki n baris dan n kolom. Contoh:
```go
var arr[5][10]int
```
array tersebut memiliki 5 baris dan 10 kolom

#### Slice & Map (array dinamis)
#### Slice
Kalau sebelumnya kita mengisi kurung siku array dengan suatu bilangan untuk menyatakan kapasitas array, di slice kita membiarkan kurung siku nya kosong (tidak diisi). Contoh:
```go
var arr[]int
```
Kapasitasnya tidak ditentukan, kapasitas array nya tergantung ada berapa elemen di dalamnya. sehingga jumlah elemen didalam nya bisa terus bertambah dengan menggunakan `append()`
Contoh penggunaan:
```go
    var arr []int
    arr = append(arr, 10, 20, 30) // Kapasitas nya menjadi 3
```

##### fungsi make()
```go
arr := make([]tipeData, len, cap)
```
`make([]tipeData, len, cap)` digunakan untuk membuat slice dengan panjang (`len`) dan kapasitas (`cap`) tertentu. `len` menunjukkan panjang awal elemen slice (otomatis terisi nilai default sesuai tipe datanya), dan `cap` menunjukkan kapasitas maksimum sebelum slice membutuhkan alokasi baru. Jadi jika jumlah elemen pada slice nya masih kurang dari atau sama dengan `cap` yang telah ditentukan, Go tidak akan mengalokasikan penyimpanan baru. Jika `cap` nya tidak ditentukan, nilai kapasitas nya akan menyesuaikan `len` nya.
```go
arr := make([]int, 3, 5)
fmt.Println(len(arr)) // Output: 3
fmt.Println(cap(arr)) // Output: 5
```

##### Slicing
Slicing digunakan untuk mengambil sebagian elemen dari array atau slice menggunakan format `array[low : high]`. Aturan batasnya yaitu indeks awal (`low`) bersifat inklusif (ikut disalin), sedangkan batas akhir (`high`) bersifat eksklusif (tidak ikut disalin, jadi berhenti di indeks `high - 1`) dikarenakan urutan indeks dimulai dari 0. Contoh: `arr[:4]` akan mengambil elemen indeks ke-(0,1,2,3).

Contoh penggunaannya:
```go
arr[:4]   // Mengambil elemen dari indeks 0 sampai sebelum indeks 4 (indeks 0, 1, 2, 3)
arr[5:]   // Mengambil elemen mulai dari indeks 5 sampai elemen terakhir
arr[:]    // Menyalin seluruh elemen dari awal hingga akhir
arr[3:5]  // Mengambil indeks 3 sampai sebelum indeks 5 (hanya indeks 3 dan 4)
```

#### Map
Merupakan array dinamis yang menggunakan `key-value`. Di `map` kita menyimpan data secara berpasangan: key dan value. Key dalam map itu bebas dan tidak harus bertipe integer. Array biasanya berindeks `0...n-1` yang bertipe integer, indeks pada `map` bisa menggunakan tipe data selain integer (`string`, `float64`, dan lainnya). 

Cara penulisan array map:
```go
var arr map[tipeDataKey]tipeDataValue
```
Contoh:
```go
var arr map[string]string
```

Kita dapat mengakses suatu elemen pada `map` dengan cara memanggil `key` nya. Contoh:
```go
var arr = map[string]string{"john":"hi", "anne":"darling"}

fmt.Println(arr["john"]) // Output: hi (mengakses value dari key "john" yaitu "hi")
arr["anne"] = "lovely" // Mengubah value dari key "anne" yang dimana value awalnya adalah "darling", sekarang diubah menjadi "lovely"
```

`map` mempunyai fungsi delete untuk menghapus pasangan `key-value` tertentu dari map dengan cara: `delete(map, key)`
```go
var arr = map[string]string{"john":"hi", "anne":"darling"}

fmt.Println(arr["john"])
arr["anne"] = "lovely"
delete(arr, "john") // Menghapus pasangan key-value dengan key "john" dari map arr
```

## Guided 
### 1. curah.go
```go
package main

import "fmt"

const NMAX int = 9999

type arrReal [NMAX]float64

// Procedure bacaData(in/out A : arrReal, in n : integer)
func bacaData(A *arrReal, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

// Procedure cetakData(in A : arrReal, in n : integer)
func cetakData(A arrReal, n int) {
	for i := 0; i < n; i++ {
		if i == n-1 {
			fmt.Printf("%.1f.\n", A[i])
		} else {
			fmt.Printf("%.1f, ", A[i])
		}
	}
}

// Procedure cariMaksMin(in A : arrReal, in n : integer, out iMaks, iMin : integer)
func cariMaksMin(A arrReal, n int, iMaks, iMin *int) {
	*iMaks = 0
	*iMin = 0
	for i := 1; i < n; i++ {
		// Menggunakan > dan < (bukan >= atau <=) agar jika ada nilai sama, indeks pertama yang diambil
		if A[i] > A[*iMaks] {
			*iMaks = i
		}
		if A[i] < A[*iMin] {
			*iMin = i
		}
	}
}

// Function rataRata(A : arrReal, n : integer) -> real
func rataRata(A arrReal, n int) float64 {
	var total float64 = 0
	for i := 0; i < n; i++ {
		total += A[i]
	}
	return total / float64(n)
}

// Procedure balikData(in/out A : arrReal, in n : integer)
func balikData(A *arrReal, n int) {
	var temp float64
	for i := 0; i < n/2; i++ {
		temp = A[i]
		A[i] = A[n-1-i]
		A[n-1-i] = temp
	}
}

func main() {
	var data arrReal
	var n, iMaks, iMin int

	// Baca banyaknya data N
	fmt.Scan(&n)

	// Validasi batas N sesuai soal (1 <= N <= 9999)
	if n >= 1 && n <= NMAX {
		// 1. Baca N data curah hujan
		bacaData(&data, n)

		// 2. Cetak data awal
		fmt.Print("Data awal: ")
		cetakData(data, n)

		// 3. Cari dan cetak nilai tertinggi & terendah beserta posisinya (indeks + 1)
		cariMaksMin(data, n, &iMaks, &iMin)
		fmt.Printf("Tertinggi: %.1f (data ke-%d)\n", data[iMaks], iMaks+1)
		fmt.Printf("Terendah: %.1f (data ke-%d)\n", data[iMin], iMin+1)

		// 4. Hitung dan cetak rata-rata (2 angka di belakang koma)
		fmt.Printf("Rata-rata: %.2f\n", rataRata(data, n))

		// 5. Balik urutan elemen tanpa array bantuan dan cetak hasilnya
		balikData(&data, n)
		fmt.Print("Data setelah dibalik: ")
		cetakData(data, n)
	}
}
```

#### Deskripsi
`curah.go` merupakan program untuk membaca sejumlah `n` data curah hujan yang disimpan di dalam array `arrReal` (berkapasitas `NMAX`), lalu menampilkan data awal, nilai tertinggi dan terendah serta posisinya, rata-rata curah hujan, dan urutan data setelah posisinya dibalik (elemen pertama menjadi terakhir, dst.).

Pertama kita memasukkan `n`. Lalu program memvalidasi agar n berada di rentang `n = 1...NMAX`. 
```go
if n >= 1 && n <= NMAX {
    ...
}
```
Jika kondisi nya `true`, selanjutnya program memanggil prosedur `bacaData` 
```go
func bacaData(A *arrReal, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}
```
untuk menginput data curah hujan dan menyimpannya ke array `data` melalui pointer `*arrReal`.
```go
bacaData(&data, n)
```
data-data yang diinputkan dari prosedur `bacaData` diisi ke variabel array (`data`) di `func main` juga. Setelah itu, data-datanya ditampilkan menggunakan prosedur `cetakData`.

Selanjutnya, program mencari nilai curah hujan tertinggi dan terendah menggunakan prosedur `cariMaksMin`. `iMaks` untuk nilai tertinggi dan `iMin` untuk nilai terendah.
```go
func cariMaksMin(A arrReal, n int, iMaks, iMin *int) {
	*iMaks = 0
	*iMin = 0
	for i := 1; i < n; i++ {
		// Menggunakan > dan < (bukan >= atau <=) agar jika ada nilai sama, indeks pertama yang diambil
		if A[i] > A[*iMaks] {
			*iMaks = i
		}
		if A[i] < A[*iMin] {
			*iMin = i
		}
	}
}
```
jika ditemukan, `*iMaks` atau `*iMin` = `i`. Lalu menampilkan hasilnya. 
```go
cariMaksMin(data, n, &iMaks, &iMin)
fmt.Printf("Tertinggi: %.1f (data ke-%d)\n", data[iMaks], iMaks+1)
fmt.Printf("Terendah: %.1f (data ke-%d)\n", data[iMin], iMin+1)
```

Program kemudian menampilkan rata-rata curah hujan dengan memanggil fungsi `rataRata` untuk mencari rata-rata curah hujannya.
```go
fmt.Printf("Rata-rata: %.2f\n", rataRata(data, n))
```

Terakhir, prosedur `balikData` membalik urutan data pada array `data`. Menukar posisi elemen pertama menjadi terakhir begitu pula sebaliknya hingga selesai. Lalu `cetakData` menampilkan data-data dengan urutan yang sudah dibalik.

## Unguided
### 1. perpustakaan.go
```go
package main

import "fmt"

const NMAX int = 100

type book struct {
	code, title string
	borrowed    int
	pages       int
}
type books [NMAX]book

func bacaData(T *books, n *int) {
	var code string
	*n = 0

	fmt.Scan(&code)
	for code != "SELESAI" && *n < NMAX {
		T[*n].code = code
		fmt.Scan(&T[*n].title, &T[*n].borrowed, &T[*n].pages)
		*n++

		fmt.Scan(&code)
	}
}

func cetakData(T books, n int) {
	for i := 0; i < n; i++ {
		fmt.Println(T[i].code, T[i].title, T[i].borrowed, T[i].pages)
	}
}

func hapusBuku(T *books, n *int, x int) {
	for i := 0; i < *n; {
		if T[i].borrowed < x {
			for j := i; j < *n-1; j++ {
				T[j] = T[j+1]
			}
			*n = *n - 1
		} else {
			i++
		}
	}
}

func totalPinjam(T books, n int) int {
	var total int
	for i := 0; i < n; i++ {
		total += T[i].borrowed
	}
	return total
}

func idxFavorit(T books, n int) int {
	if n == 0 {
		return -1
	}

	terFavorit := 0
	for i := 1; i < n; i++ {
		if (T[i].borrowed > T[terFavorit].borrowed) ||
			(T[i].borrowed == T[terFavorit].borrowed && T[i].pages < T[terFavorit].pages) {
			terFavorit = i
		}
	}
	return terFavorit
}

func main() {
	var T books
	var n, x int

	// Input
	bacaData(&T, &n)
	fmt.Scan(&x)

	// Data awal
	fmt.Println()
	fmt.Println("Data awal:")
	cetakData(T, n)

	// Hapus & data setetlah dihapus
	fmt.Println()
	hapusBuku(&T, &n, x)
	fmt.Printf("Data setelah penghapusan (peminjaman >= %d):\n", x)
	if n == 0 {
		fmt.Println("Tidak ada buku tersisa")
		return
	}
	cetakData(T, n)

	fmt.Println()
	fmt.Println("Total peminjaman:", totalPinjam(T, n))
	idx := idxFavorit(T, n)
	fmt.Println("Buku paling sering dipinjam:")
	fmt.Println(T[idx].code, T[idx].title, T[idx].borrowed, T[idx].pages)
}
```

#### Output
![Screenshot Output Unguided](/praktikum/11-array/unguided/output.png)

#### Deskripsi
`perpustakaan.go` merupakan program untuk menyimpan dan mengolah data buku perpustakaan yang terdiri dari kode, judul, jumlah peminjaman, dan jumlah halaman. Data-datanya disimpan dan dikumpulkan ke dalam array `T` yang bertipe `books` dan berkapasitas `NMAX`.

Pertama program memanggil prosedur `bacaData`, prosedur `bacaData` meminta input data-data buku dengan perulangan hingga `code` yang dimasukkan adalah `"SELESAI"` atau array nya telah penuh dengan jumlah data yang tersimpan melalui pointer `*n`. 
```go
func bacaData(T *books, n *int) {
	var code string
	*n = 0

	fmt.Scan(&code)
	for code != "SELESAI" && *n < NMAX {
		T[*n].code = code
		fmt.Scan(&T[*n].title, &T[*n].borrowed, &T[*n].pages)
		*n++

		fmt.Scan(&code)
	}
}
```

Lalu program membaca input `x`. Nilai `x` ini akan dijadikan sebagai batas minimum peminjaman (`borrowed`). 

Kemudian program menampilkan data awal (sebelum ada penghapusan) lewat prosedur `cetakData`. 

Lalu prosedur `hapusBuku` dipanggil, dan selanjutnya prosedur `hapusBuku` menghapus buku yang `borrowed < x` dengan cara menggeser elemen di kanannya ke kiri (`T[j] = T[j+1]`) dan mengurangi `*n`.
```go
func hapusBuku(T *books, n *int, x int) {
	for i := 0; i < *n; {
		if T[i].borrowed < x {
			for j := i; j < *n-1; j++ {
				T[j] = T[j+1]
			}
			*n = *n - 1
		} else {
			i++
		}
	}
}
```
Jika tidak ada buku yang tersisa atau `n == 0` program akan menampilkan:
```go
if n == 0 {
    fmt.Println("Tidak ada buku tersisa")
    return
}
```
Jika kondisi tersebut `false` berarti buku masih ada, dan program memanggil prosedur `cetakData` untuk menampilkan lagi data-data nya setelah penghapusan. Lalu program menampilkan `totalPinjam` (total peminjaman dari buku yang tersisa) yang dihitung dari fungsi `totalPinjam`
```go
func totalPinjam(T books, n int) int {
	var total int
	for i := 0; i < n; i++ {
		total += T[i].borrowed
	}
	return total
}
```
Dan terakhir menampilkan data-data buku yang mempunyai `borrowed` paling tinggi melalui fungsi `idxFavorit` (jika jumlah peminjamannya sama, dipilih yang jumlah halamannya lebih sedikit).

```go
func idxFavorit(T books, n int) int {
	if n == 0 {
		return -1
	}

	terFavorit := 0
	for i := 1; i < n; i++ {
		if (T[i].borrowed > T[terFavorit].borrowed) ||
			(T[i].borrowed == T[terFavorit].borrowed && T[i].pages < T[terFavorit].pages) {
			terFavorit = i
		}
	}
	return terFavorit
}
```
lalu ditampilkan...
```go
idx := idxFavorit(T, n)
fmt.Println("Buku paling sering dipinjam:")
fmt.Println(T[idx].code, T[idx].title, T[idx].borrowed, T[idx].pages)
```

## Kesimpulan
### Tipe Data Bentukan
Dengan tipe bentukan kita dapat mengaliaskan sebuah tipe data dengan nama tipe data yang baru supaya lebih ringkas, dan lebih mudah diingat.

### Struct
Kita juga dapat membuat type `struct` untuk mengelompokkan beberapa kumpulan variabel (yang disebut `field`) menjadi satu kesatuan. Setiap field dapat memiliki tipe data yang berbeda-beda, sehingga kita bisa menyimpan beberapa informasi yang saling berkaitan dalam satu variabel yang bertipe data `NamaStruct` tersebut. Untuk mengakses `field` dalam sebuah `struct`, kita bisa menggunakan operator titik (.) lalu diikuti dengan nama field yang ingin diakses. Dengan cara ini, kita dapat mengambil atau mengubah nilai dari field tersebut melalui variabel struct. Contoh:
```go
type Mahasiswa struct {
    nama string
    umur int
}

var mhs Mahasiswa

mhs.nama = "John"
mhs.umur = 20

fmt.Println(mhs.nama) // Output: John
fmt.Println(mhs.umur) // Output: 20
```

### Array
Merupakan kumpulan elemen dengan tipe data yang sama yang disimpan dalam satu variabel. Array disimpan berurutan dan array dapat diakses menggunakan indeks secara berurutan. Setiap elemen memiliki indeks yang dimulai dari 0, dan kita dapat mengakses setiap elemen berdasarkan indeksnya. Array yang memiliki ukuran atau jumlah elemen yang telah ditetapkan sejak variabel nya dideklarasikan disebut sebagai array statis. Array yang ukurannya tetap dan tidak dapat diubah setelah dibuat. Contoh:
```go
var angka [3]int = [3]int{10, 20, 30} // Memiliki kapasitas 3 elemen
```

### Slice & Map
- **Slice**
Slice bisa dibilang array yang bersifat dinamis karena ukurannya tidak ditetapkan di awal (`[]tipeData`). Kita dapat menambahkan elemen baru menggunakan fungsi `append()`, atau menentukan panjang (`len`) dan kapasitas (`cap`) awalnya memakai fungsi `make([]tipeData, len, cap)`. Ketika jumlah elemennya telah melebihi `cap` nya, Go baru akan mengalokaiskan penyimpanan baru ke slice nya. Selain itu, kita bisa mengambil sebagian elemen array atau slice menggunakan slicing `array[low : high]` dengan aturan batas awal inklusif dan batas akhir eksklusif (`high - 1`). Contoh:
```go
arr := []int{10, 20, 30}
arr = append(arr, 40) // Elemen bertambah menjadi [10 20 30 40]
potongan := arr[1:3]  // Mengambil indeks 1 dan 2 -> [20 30]
```

- **Map**
Map merupakan array dinamis yang menyimpan data secara berpasangan dalam bentuk `key-value`. Berbeda dengan array biasa yang indeksnya berupa bilangan bulat (`0...n-1`), `key` pada map bebas dan bisa menggunakan tipe data selain integer (seperti `string` atau `float64`). Kita dapat mengakses dan mengubah nilai pada map dengan memanggil `key`-nya, serta menghapus pasangan `key-value` tertentu menggunakan fungsi `delete(map, key)`. Contoh:
```go
data := map[string]string{"john": "hi", "anne": "darling"}
data["anne"] = "lovely" // Mengubah value dari key "anne"
delete(data, "john")    // Menghapus pasangan key-value "john"
```

Dengan praktikum ini saya bisa lebih memahami beberapa perilaku array termasuk slice dan map, dan juga bagaimana cara menyimpan kumpulan data ke dalam array dengan memanfaatkan type struct supaya variabel-variabel yang bersangkutan bisa menjadi satu kesatuan dan dapat disimpan serta diolah bersama dengan lebih rapi, sehingga lebih mudah dikelola di dalam program.

## Referensi
#### 1. Modul 11 Algoritma Pemrograman (Praktikum) - Tipe Bentukan & Array