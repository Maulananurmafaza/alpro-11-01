# <h1 align="center">Laporan Praktikum Modul 14 - Searching dan Sorting </h1>
<p align="center">[Maulana Nur Mafaza] - [109092600015]</p>

## Dasar Teori

### A. Searching
proses mencari suatu data tertentu di dalam kumpulan data, seperti array, berdasarkan nilai yang ingin ditemukan.

### B. Sorting
proses mengurutkan data berdasarkan aturan tertentu, misalnya dari nilai terkecil ke terbesar (ascending) atau dari terbesar ke terkecil (descending).

## Guided

### 1. urutCari.go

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
 program mengurutkan N bilangan bulat berbeda yang disimpan dalam array secara ascending menggunakan algoritma Insertion Sort, kemudian mencari sejumlah Q bilangan pada array yang sudah terurut menggunakan Binary Search. Untuk setiap pencarian, tampilkan indeks ditemukannya bilangan serta banyaknya langkah pencarian.

 ## Unguided

### 1. penonton.go

```go
package main
import "fmt"

const NMAX int = 100

type Penonton struct {
	ID, NomorKursi int
	Nama string
}
type arrPenonton [NMAX]Penonton

func selectionSortKursi (T *arrPenonton, n int) {
	for i := 0; i < n-1; i++ {
		min := i

		for j := i + 1; j < n; j++ {
			if T[j].NomorKursi < T[min].NomorKursi {
				min = j
			}
		}
		T[i], T[min] = T[min], T[i]
	}
}

func cariKursi (T arrPenonton, n, k int) int {
	awal := 0
	akhir := n - 1

	for awal <= akhir {
		tengah := (awal + akhir) / 2

		if T[tengah].NomorKursi == k {
			return tengah
		} else if T[tengah].NomorKursi < k {
			awal = tengah + 1
		} else {
			akhir = tengah - 1
		}
	}
	return -1
}

func main (){
	var T arrPenonton
	var n, q, k int

	fmt.Scan(&n)

	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].ID, &T[i].Nama, &T[i].NomorKursi)
	}
	selectionSortKursi(&T, n)

	fmt.Println("=== DAFTAR PENONTON (URUT NOMOR KURSI) ===")

	for i := 0; i < n; i++ {
		fmt.Printf("Kursi %d: %s (ID %d)\n",
			T[i].NomorKursi, T[i].Nama, T[i].ID)
	}
	fmt.Scan(&q)

	fmt.Println("=== HASIL PENCARIAN ===")

	for i := 0; i < q; i++ {
		fmt.Scan(&k)

		idx := cariKursi(T, n, k)

		if idx != -1 {
			fmt.Printf("Kursi %d ditempati %s\n", k, T[idx].Nama)
		} else {
			fmt.Printf("Kursi %d kosong\n", k)
		}
	}
}
```

##### Output
https://github.com/Maulananurmafaza/alpro-11-01/blob/main/praktikum/14-sorting/unguided/penonton_output.png

#### Deskripsi
Program dibuat untuk menyimpan data penonton yang terdiri dari ID, nama, dan nomor kursi menggunakan struct dan array. Selanjutnya, data penonton diurutkan berdasarkan nomor kursi dari terkecil hingga terbesar menggunakan metode Selection Sort. Setelah data terurut, program melakukan pencarian nomor kursi menggunakan Binary Search untuk mengetahui apakah kursi tersebut sudah ditempati atau masih kosong

## Kesimpulan
sorting digunakan untuk mengurutkan data, sedangkan searching digunakan untuk mencari data tertentu. Selection Sort dan Insertion Sort memiliki cara kerja yang berbeda, tetapi memiliki tujuan yang sama. Dengan menggunakan Binary Search, pencarian data menjadi lebih mudah dan efisien karena data sudah diurutkan terlebih dahulu.

## Referensi
1. OpenDSA. (2024). Data Structures and Algorithms: Sorting. Virginia Tech. Materi Insertion Sort dan Materi Selection Sort.
2. Go Documentation. The Go Programming Language. Dokumentasi resmi Go