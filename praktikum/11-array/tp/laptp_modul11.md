# <h1 align="center">Tugas Pendahuluan Modul 11 - Array</h1>
<p align="center">Muhamad Nawaf Abduh - 109092630003</p>

### 1. pelamar.go
```go
package main
import "fmt"

const NMAX int = 100
type applicant struct {
	id, name     string
	testGrade    float64
	testDuration int
}

type applicants [NMAX]applicant

func bacaPelamar(A *applicants, n *int) {
	var id string
	*n = 0
	fmt.Scan(&id)
	for id != "END" && *n < NMAX {
		A[*n].id = id
		fmt.Scan(&A[*n].name, &A[*n].testGrade, &A[*n].testDuration)
		*n++
		fmt.Scan(&id)
	}
}

func cetakPelamar(A applicants, n int) {
	for i := 0; i < n; i++ {
		fmt.Printf("%s %s %.1f %d\n", A[i].id, A[i].name, A[i].testGrade, A[i].testDuration)
	}
}

func salinLolos(A applicants, n int, batas float64, B *applicants, m *int) {
	*m = 0
	for i := 0; i < n; i++ {
		if A[i].testGrade >= batas {
			B[*m] = A[i]
			*m++
		}
	}
}

func rataDurasi(B applicants, m int) float64 {
	if m == 0 {
		return 0
	}
	total := 0
	for i := 0; i < m; i++ {
		total += B[i].testDuration
	}
	return float64(total) / float64(m)
}

func main() {
	var data, lolos applicants
	var n, m int
	var batas float64

	bacaPelamar(&data, &n)
	fmt.Scan(&batas)

	salinLolos(data, n, batas, &lolos, &m)

	fmt.Println("Data awal:")
	cetakPelamar(data, n)

	if m == 0 {
		fmt.Println("Tidak ada pelamar yang lolos")
	} else {
		fmt.Printf("Pelamar lolos (nilai >= %.1f):\n", batas)
		cetakPelamar(lolos, m)
		fmt.Println("Jumlah pelamar lolos:", m)
		fmt.Printf("Rata-rata durasi: %.2f menit\n", rataDurasi(lolos, m))
	}
}
```

##### Output
![Screenshot output](/praktikum/11-array/tp/soal1/output.png)

#### Deskripsi
`pelamar.go` merupakan program untuk menyimpan data-data pelamar yang terdiri dari ID, nama, nilai tes, dan durasi tes (dalam satuan menit). Setiap data direpresentasikan oleh tipe data struct yaitu `applicant`, lalu data-datanya disimpan di dalam array `applicants` yang berkapasitas `NMAX`.

Prosedur `bacaPelamar` menginput ID terlebih dahulu, lalu menginput nama, nilai, dan durasi selama ID bukan `"END"` dan array belum penuh. Jumlah data yang berhasil diinput disimpan melalui parameter pointer `*n`.
```go
for id != "END" && *n < NMAX {
	A[*n].id = id
	fmt.Scan(&A[*n].name, &A[*n].testGrade, &A[*n].testDuration)
	*n++
	fmt.Scan(&id)
}
```

Setelah selesai menginputkan data-data pelamar, yaitu ketika id yang diinputkan adalah "END" atau ketika sudah mencapai batas maksimum kapasitas array, program meminta untuk menginputkan batas (digunakan untuk nilai minimum supaya pelamar bisa lolos). Selanjutnya prosedur `salinLolos` memeriksa nilai setiap pelamar dan menyimpan data-data pelamar yang lolos ke parameter pointer B `B *applicants` lalu mengirimkan data nya dari pointer nya ke array `lolos`di `main`. Parameter pointer `m` menyimpan jumlah pelamar yang berhasil lolos.
```go
if A[i].testGrade >= batas {
	B[*m] = A[i]
	*m++
}
```

### 2. nama.go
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
![Screenshot output](/praktikum/11-array/tp/soal2/output.png)

#### Deskripsi
`nama.go` merupakan program untuk menyimpan dan mengolah data peserta yang terdiri dari ID, nama, nilai, dan durasi. Setiap peserta direpresentasikan oleh tipe struct `Peserta`, dan data-data peserta nya disimpan dalam array `TabPeserta` bertipe `Peserta` yang memiliki kapasitas `NMAX`.

Pada fungsi `main`, program membaca jumlah peserta dan data setiap peserta, lalu memanggil fungsi `idxTerbaik` dan `idxTerendah` untuk mencari indeks peserta dengan nilai tertinggi dan terendah. Jika terdapat peserta dengan nilai yang sama, peserta terbaik dipilih berdasarkan durasi yang lebih singkat, sedangkan peserta dengan nilai terendah dipilih berdasarkan durasi yang lebih lama.
```go
if T[i].nilai > T[idx].nilai ||
	(T[i].nilai == T[idx].nilai && T[i].durasi < T[idx].durasi) {
	idx = i
}
```

Fungsi `diAtasRata` menjumlahkan nilai seluruh peserta, kemudian menghitung jumlah peserta yang nilainya lebih besar dari rata-rata. Perbandingan dilakukan dengan mengalikan nilai peserta dengan jumlah peserta dan membandingkannya dengan total nilai. Setelah itu, program menampilkan data peserta terbaik, peserta dengan nilai terendah, dan jumlah peserta yang nilainya di atas rata-rata.
```go
if T[i].nilai*n > total {
	count++
}
```

## Kesimpulan
Dari TP ini saya paham bahwa: 
1. Array
Array merupakan kumpulan elemen dengan tipe data yang sama yang berfungsi untuk menyimpan dan mengolah data yang sejenis.

2. Tipe bentukan
Tipe Bentukan atau alias merupakan tipe bentukan yang dimana kita mendefinisikan tipe data baru dari tipe data yang sudah ada di Golang menggunakan kata kunci `type`.

3. Struct
serta `struct` untuk mengelompokkan beberapa variabel yang bersangkutan dalam satu kesatuan. Struct dapat dideklarasikan dengan `type`, kemudian diikuti nama structure nya, kemudian `struct`
```go
type mahasiswa struct {
	nama, jurusan string
	nim int
}
```

Dan dari adanya TP modul ini, akan sangat berguna karena saya akan bisa menjadi jauh lebih mudah materi praktikum yang lebih mendetail nya nanti.
