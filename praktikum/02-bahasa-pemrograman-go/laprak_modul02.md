# <h1 align="center">Laporan Praktikum Modul 02 - Bahasa Pemrograman Go</h1>
<p align="center">Muhamad Nawaf Abduh - 109092630003</p>

## Dasar Teori
Bahasa pemrograman Go merupakan bahasa pemrograman yang diimplementasikan sebagai kompilator atau compiler. Kompilator go akan menerjemahkan `source code` dan menciptakan file executable  
### 1. Struktur Pemrograman Go
Dalam bahasa Go, program utama selalu memiliki dua komponen wajib berikut, yaitu:
- `package main`: penanda bahwa file kode sumber tersebut berisi program utama yang dapat dieksekusi.
- `func main()`: fungsi utama yang berisi blok kode yang akan dijalankan pertama kali saat program dieksekusi.

Di dalam kode program kita juga dapat menyertakan paket tambahan menggunakan `import` (misalnya `import "fmt"` untuk input/output standar seperti `Println`, `Print`, `Printf`, dan `Scan`) serta **komentar**. Komentar bukan merupakan bagian dari kode yang dieksekusi dan dapat ditulis di mana saja dalam program untuk memberi catatan:
- Komentar satu baris diawali dengan garis miring ganda (`//`) hingga akhir baris.
- Komentar beberapa baris diawali dengan karakter `/*` dan diakhiri dengan `*/`.

Contoh kerangka dasar program Go:
```go
// Setiap program utama dimulai dengan "package main"
package main

// Impor paket yang dibutuhkan, "fmt" berisi proses I/O standar
import "fmt"

// Kode program utama dalam "fungsi main"
func main() {
	...
}
```

Contoh program sederhana dalam bahasa Go (`hello.go`):
```go
package main

import "fmt"

func main() {
	var greetings = "Hello Worlds"
	var a, b int

	fmt.Println(greetings)
	fmt.Scanln(&a, &b)
	fmt.Printf("%v + %v = %v\n", a, b, a+b)
}
```
- `package main` Menandakan bahwa file `hello.go` merupakan program utama.
- `import "fmt"` Mengimpor library standar `fmt` agar program dapat menggunakan perintah input dan output ke layar.
- `func main() { ... }` Menjadi titik awal eksekusi instruksi-instruksi di dalam program.
- `fmt.Println(greetings)` Mencetak isi variabel `greetings` ke layar disertai baris baru.
- `fmt.Scanln(&a, &b)` Membaca masukan dari pengguna untuk disimpan ke variabel `a` dan `b`.
- `fmt.Printf("%v + %v = %v\n", a, b, a+b)` Mencetak keluaran terformat ke layar dengan mengganti placeholder `%v` sesuai nilai `a`, `b`, dan hasil penjumlahan `a+b`.

### 2. Koding, Kompilasi, dan Eksekusi Go

#### Koding
Penulisan kode sumber pada bahasa Go memiliki aturan dasar sebagai berikut:
- Setiap program Go disimpan dalam file teks dengan ekstensi `.go` 
- Setiap satu program lengkap Go disimpan dalam satu folder tersendiri. Satu program Go dapat dipecah ke dalam beberapa file `.go` selama masih berada di folder yang sama.

#### Kompilasi
Bahasa pemrograman umumnya diimplementasikan sebagai *interpreter* atau *kompilator*:
- **Interpreter** membaca setiap baris instruksi dan langsung mengeksekusinya, dengan hanya sedikit pemeriksaan apakah penulisan keseluruhan program sudah benar atau belum.
- **Kompilator** memeriksa keseluruhan program sumber terlebih dahulu lalu mengubahnya menjadi program executable. Dengan cara ini, konsistensi penulisan kode diperiksa sebelum program dieksekusi, serta memungkinkan proses optimasi sehingga program berjalan dengan efisien. Go diimplementasikan sebagai **kompilator**.

#### Alur Kompilasi dan Eksekusi
Langkah-langkah yang dilakukan untuk mengkompilasi dan mengeksekusi program Go melalui terminal atau shell (misalnya `cmd.exe` pada Windows) adalah sebagai berikut:
- Buka terminal dan masuk (`cd`) ke folder tempat program disimpan.
- Jalankan perintah `go build` atau `go build namafile.go` untuk mengkompilasi kode sumber.
- Jika kompilasi gagal, pelajari pesan *error* yang muncul, perbaiki kode sumbernya, lalu ulangi proses `go build`.
- Jika kompilasi berhasil, pada folder tersebut akan dihasilkan file eksekutabel dengan nama yang sama dan berakhiran `.exe` (untuk Windows).
- Jalankan file eksekutabel tersebut langsung dari terminal yang sama. Hindari menjalankan program dengan mengklik file eksekutabel secara langsung dari *file explorer*, karena program berbasis teks tidak dirancang dengan antarmuka jendela Windows sehingga terminal akan langsung tertutup setelah selesai.

Contoh sesi kompilasi dan eksekusi di terminal:
```text
C:\users\go\src\hello>go build hello.go
C:\users\go\src\hello>dir
6/29/2019  7:15 PM             1,727 hello.go
6/29/2019  7:18 PM         2,198,528 hello.exe

C:\users\go\src\hello>hello
Selamat datang di dunia DAP
7 5
7 + 5 = 12
```
- `go build hello.go` Mengkompilasi file `hello.go` menjadi file eksekutabel `hello.exe`.
- `hello` Menjalankan program eksekutabel `hello.exe` melalui terminal, menerima input `7` dan `5`, lalu menampilkan hasil `7 + 5 = 12`.

### 3. Beberapa Perintah Command Line `go`
Semua proses pengelolaan program dalam bahasa Go dilakukan melalui utilitas `go`. Beberapa perintah dasar yang sering digunakan antara lain:
- `go build`: mengkompilasi seluruh file program sumber yang ada di dalam folder menjadi sebuah program eksekutabel.
- `go build file.go`: mengkompilasi satu file program sumber `file.go` saja.
- `go fmt`: membaca seluruh program sumber dalam folder dan memformat ulang penulisannya agar sesuai dengan standar penulisan bahasa Go.
- `go clean`: membersihkan file-file hasil kompilasi di dalam folder sehingga hanya tersisa file program sumbernya saja.

## Guided
### 1. skor.go

```go
package main

import "fmt"

func main() {
	var (
		nama string
		skorBahasaInggris, skorMatematika int
		rataRata int
	)

	// Membaca input dari pengguna
	fmt.Scan(&nama)
	fmt.Scan(&skorBahasaInggris)
	fmt.Scan(&skorMatematika)

	// Operasi
	totalSkor := skorBahasaInggris + skorMatematika
	rataRata = (totalSkor) / 2

	// Output
	fmt.Println(nama)
	fmt.Println(totalSkor)
	fmt.Println(rataRata)
}
```

#### Deskripsi
`skor.go` merupakan program yang dibuat untuk menghitung total skor dan nilai rata-rata dari dua nilai, yaitu `skorBahasaInggris` dan `skorMatematika`. Kita menginputkan `nama`, `skorBahasaInggris`, dan `skorMatematika` menggunakan `fmt.Scan(...)`
```go
	fmt.Scan(&nama)
	fmt.Scan(&skorBahasaInggris)
	fmt.Scan(&skorMatematika)
```
lalu, kedua skor yang kita inputkan dijumlahkan ke dalam variabel `totalSkor` dan dihitung rata-ratanya dengan rumus `(totalSkor) / 2` yang disimpan ke variabel `rataRata`
```go
	totalSkor := skorBahasaInggris + skorMatematika
	rataRata = (totalSkor) / 2
```
dan `nama`, `totalSkor`, serta `rataRata` ditampilkan menggunakan
```go
	fmt.Println(nama)
	fmt.Println(totalSkor)
	fmt.Println(rataRata)
```

### 2. tukar.go
```go
papackage main

import "fmt"

func main() {
	var (
		a int
		b int
	)

	// Input nilai a dan b
	fmt.Print("Masukkan nilai a: ")
	fmt.Scan(&a)
	fmt.Print("Masukkan nilai b: ")
	fmt.Scan(&b)

	// Tukar nilai a dan b
	a, b = b, a

	// Output hasil setelah ditukar
	fmt.Println(a)
	fmt.Println(b)
}
```

#### Deskripsi
`tukar.go` merupakan program untuk menukarkan nilai dua bilangan bulat pada variabel `a` dan `b`. Kita menginputkan nilai `a` dan `b` terlebih dahulu menggunakan `fmt.Scan(&a)` dan `fmt.Scan(&b)`.

Pertukaran dilakukan langsung dengan cara:
```go
	a, b = b, a
```
1. `a` diisi dengan nilai `b`.
2. `b` diisi dengan nilai `a`.

Maka, nilai akhirnya adalah `a` yang berisi nilai `b` dan `b` yang berisi nilai `a`, yang kemudian ditampilkan menggunakan `fmt.Println(a)` dan `fmt.Println(b)`.

### 3. lingkaran.go
```go
package main

import "fmt"

func main() {
	phi := 3.14

	var (
		r, luas float64
	)

	// Input
	fmt.Print("Masukkan jari-jari lingkaran: ")
	fmt.Scanln(&r)

	// Operasi
	luas = phi * r * r

	// Output
	fmt.Println(luas)
}
```

#### Deskripsi
`lingkaran.go` merupakan program yang dibuat untuk menghitung luas lingkaran berdasarkan nilai jari-jari (`r`) yang diinputkan. Pertama kita mendeklarasikan nilai `phi := 3.14`, lalu menginputkan nilai jari-jari `r` bertipe `float64`
```go
	fmt.Scan(&r)
```
lalu, nilai `r` yang kita inputkan dihitung menggunakan rumus `luas = phi * r * r`
```go
	luas = phi * r * r
```
dan hasil perhitungan luas lingkaran pada variabel `luas` ditampilkan menggunakan
```go
	fmt.Println(luas)
```

## 4. suhu.go
```go
package main

import "fmt"

func main() {
	var (
		celcius,kelvin,fahrenheit,raemur float64
	)


	// Input
	fmt.Println("Konversi suhu.\n Masukkan suhu dalam satuan Celcius untuk di konversi ke satuan Fahrenheit, Raemur, dan Kelvin")
	fmt.Scanln(&celcius)

	// Konversi suhu
	fahrenheit = celcius * 9 / 5 + 32
	raemur = celcius * 4 / 5
	kelvin = celcius + 273.15

	// Output
	fmt.Print("\n",fahrenheit, raemur, kelvin)
}
```

#### Deskripsi
`suhu.go` merupakan program yang dibuat untuk mengkonversi suhu dari satuan `Celcius` ke satuan `Fahrenheit`, `Raemur`, dan `Kelvin`. Kita menginputkan suhu dalam satuan `celcius` bertipe `float64`
```go
	fmt.Scan(&celcius)
```
lalu, nilai `celcius` yang kita inputkan dikonversikan ke masing-masing satuan dengan rumus:
```go
	fahrenheit = celcius * 9 / 5 + 32
	raemur = celcius * 4 / 5
	kelvin = celcius + 273.15
```
dan nilai `fahrenheit`, `raemur`, serta `kelvin` hasil konversi ditampilkan menggunakan
```go
	fmt.Print("\n",fahrenheit, raemur, kelvin)
```


## Unguided

### 1. kalkulator.go
```go
package main

import "fmt"

func main() {
	var (
		a, b int
	)

	// Input
	fmt.Println("Masukkan 2 angka untuk menampilkan hasil operasi dari kedua angka tersebut (+, -, *, /, %) ")
	fmt.Println("Masukkan angka pertama: ")
	fmt.Scanln(&a)

	for {
		fmt.Println("\nMasukkan angka kedua: ")
		fmt.Scanln(&b)

		if b == 0 {
			fmt.Println("Angka kedua tidak boleh 0. Silahkan coba lagi! ")
			continue
		}

		break
	}
	
	// Output menggunakan formatting
	// % merupakan placeholder yang akan menampilkan nilai dari argumen setelahnya sesuai urutan
	// d merupakan verb integer yang
	fmt.Println("Hasil :")
	fmt.Printf("\n%d + %d = %d\n", a, b, a+b)
	fmt.Printf("%d - %d = %d\n", a, b, a-b)
	fmt.Printf("%d * %d = %d\n", a, b, a*b)
	fmt.Printf("%d / %d = %d\n", a, b, a/b)
	fmt.Printf("%d %% %d = %d\n", a, b, a%b)	
}
```

#### Output
![Screenshot Output Unguided](/praktikum/02-bahasa-pemrograman-go/unguided/kalkulator/output.png)

#### Deskripsi
`kalkulator.go` merupakan program untuk menghitung dan menampilkan hasil lima operasi aritmatika (`+`, `-`, `*`, `/`, `%`) dari dua bilangan bulat `a` dan `b` yang diinputkan.

Pertama kita menginputkan nilai `a` menggunakan `fmt.Scan(&a)`. Selanjutnya untuk nilai `b`, program menggunakan perulangan `for` dengan pengecekan `if b == 0` agar nilai `b` yang dimasukkan tidak bernilai `0` (untuk menghindari pembagian dengan nol pada operasi `/` dan `%`):
```go
	for {
		fmt.Println("\nMasukkan angka kedua: ")
		fmt.Scan(&b)

		if b == 0 {
			fmt.Println("Angka kedua tidak boleh 0. Silahkan coba lagi! ")
			continue
		}

		break
	}
```
Jika `b == 0`, program meminta input ulang menggunakan `continue`. Jika `b` tidak sama dengan `0`, perulangan dihentikan menggunakan `break`.

Setelah kedua nilai diperoleh, hasil penjumlahan (`a+b`), pengurangan (`a-b`), perkalian (`a*b`), pembagian (`a/b`), dan sisa bagi (`a%b`) ditampilkan menggunakan `fmt.Printf(...)` dengan format `%d` untuk menampilkan bilangan bulat (serta `%%` untuk mencetak karakter `%`).

### 2. cacahuang.go

```go
package main

import "fmt"

func main () {
	var (
		uangRupiah, lembar10rb, lembar5rb, lembar1rb int
	)

	// Input
	fmt.Println("Masukkan jumlah uang dalam rupiah: ")
	fmt.Scanln(&uangRupiah)

	// Operasi
	lembar10rb = uangRupiah / 10000 // bagi 10rb
	uangRupiah %= 10000 // sisa setelah dibagi 10rb
	lembar5rb = uangRupiah / 5000 // sisa tadi dibagi 5rb
	uangRupiah %= 5000 // sisa setelah dibagi 5rb
	lembar1rb = uangRupiah / 1000 // sisa tadi dibagi 1rb

	// Output
	fmt.Printf("\n%d Lembar uang 10000\n", lembar10rb)
	fmt.Printf("\n%d Lembar uang 5000\n", lembar5rb)
	fmt.Printf("\n%d Lembar uang 1000\n", lembar1rb)
}
```

#### Output
![Screenshot Output Unguided](/praktikum/02-bahasa-pemrograman-go/unguided/cacahuang/output.png)


#### Deskripsi
`cacahuang.go` merupakan program untuk menghitung jumlah lembar pecahan uang `10000`, `5000`, dan `1000` dari nominal uang rupiah yang dimasukkan ke variabel `uangRupiah`. Semua itu dihitung secara berurutan dari pecahan terbesar ke terkecil menggunakan pembagian bulat (`/`) dan sisa bagi (`%=`):
- `lembar10rb = uangRupiah / 10000` menghitung banyaknya pecahan `10000`, lalu `uangRupiah %= 10000` mengambil sisa uang setelah dikurangi pecahan `10000`.
- `lembar5rb = uangRupiah / 5000` menghitung banyaknya pecahan `5000` dari sisa uang tersebut, lalu `uangRupiah %= 5000` mengambil sisa uangnya lagi.
- `lembar1rb = uangRupiah / 1000` menghitung banyaknya pecahan `1000` dari sisa uang terakhir.

Hasil jumlah lembar masing-masing pecahan kemudian ditampilkan menggunakan `fmt.Printf(...)` dengan format `%d`
```go
	fmt.Printf("\n%d Lembar uang 10000\n", lembar10rb)
	fmt.Printf("\n%d Lembar uang 5000\n", lembar5rb)
	fmt.Printf("\n%d Lembar uang 1000\n", lembar1rb)
```

## Kesimpulan
### 1. Golang sebagai Bahasa Kompilator
Golang merupakan bahasa pemrograman yang diimplementasikan sebagai kompilator. Artinya, seluruh kode sumber pada file berekstensi `.go` akan diperiksa terlebih dahulu seperti konsistensi penulisan kode dan penggunaan tipe data. Proses kompilasi ini dapat dilakukan menggunakan perintah `go build`, yang berfungsi untuk menerjemahkan kode sumber Go menjadi file executable. Dengan demikian, program tidak perlu dikompilasi ulang setiap kali ingin dijalankan, selama tidak terdapat perubahan pada kode sumber.

### 2. Input/Output
Proses input dan output sederhana pada program Go dilakukan dengan mengimpor library standar `fmt`. Untuk membaca masukan dari pengguna dapat menggunakan `fmt.Scan()` atau `fmt.Scanln()`, sedangkan untuk menampilkan keluaran ke layar dapat menggunakan `fmt.Print` (tanpa baris baru), `fmt.Println` (disertai baris baru di akhir), maupun `fmt.Printf` (keluaran berformat dengan placeholder seperti `%v` atau `%d`).

### 3. Struktur Program Go
Program utama dalam bahasa Go selalu memiliki dua komponen wajib, yaitu `package main` sebagai penanda bahwa file tersebut berisi program utama dan `func main()` sebagai blok kode utama yang pertama kali dijalankan saat program dieksekusi. Di dalam struktur program juga dapat ditambahkan `import` untuk menggunakan paket yang dibutuhkan seperti `import "fmt"`.

## Referensi
#### 1. Materi Pekan 2 di LMS - Skema dan Struktur Algoritma