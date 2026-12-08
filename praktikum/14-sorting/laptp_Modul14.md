# <h1 align="center">Tugas Pendahuluan Modul 13 - Find Min Max </h1>
<p align="center">[Maulana Nur Mafaza] - [109092600015]</p>

### 1. digitPuluhan

```go
package main

import "fmt"

const NMAX = 100
type arrInt [NMAX]int

func puluhan (x int) int {
	return (x / 10) % 10
}

func insertionSortPuluhan (A *arrInt, n int) {
	for i := 1; i < n; i++ {
		key := A[i] 
		j := i - 1

		for j >= 0 && (puluhan(A[j]) > puluhan(key) ||
            (puluhan(A[j]) == puluhan(key) && A[j] > key)) {
            A[j+1] = A[j]
            j--
        }
		A[j+1] = key
	}
	
}

func cariPuluhan (A arrInt, n, d int) {
	fmt.Printf("Bilangan dengan digit puluhan %d: ", d)

    ketemu := false

    for i := 0; i < n; i++ {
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
    var n, d int

    fmt.Scan(&n)

    for i := 0; i < n; i++ {
        fmt.Scan(&A[i])
    }
    fmt.Scan(&d)

    insertionSortPuluhan(&A, n)

    fmt.Print("Data setelah sorting: ")
    for i := 0; i < n; i++ {
        if i > 0 {
            fmt.Print(" ")
        }
        fmt.Print(A[i])
    }
    fmt.Println()

    cariPuluhan(A, n, d)
}
```

##### Output
https://github.com/Maulananurmafaza/alpro-11-01/blob/main/praktikum/14-sorting/tp/digitPuluhan/digitPuluhan_output.png

#### Deskripsi
Soal ini membahas pengurutan sekumpulan bilangan bulat positif menggunakan metode Insertion Sort Modifikasi. Pengurutan dilakukan berdasarkan digit puluhan secara ascending (dari kecil ke besar). Jika terdapat bilangan dengan digit puluhan yang sama, pengurutan dilanjutkan berdasarkan nilai bilangan secara ascending. Setelah data terurut, program menggunakan Sequential Search untuk mencari dan menampilkan semua bilangan yang memiliki digit puluhan sesuai dengan angka yang dicari.

### 2. lomba

```go
package main
import "fmt"

const NMAX = 100
type peserta struct {
	id, nama string
	nilai int
	durasi int
}
type TabPeserta [NMAX]peserta


func selectionSortPeserta(T *TabPeserta, n int) {
    for i := 0; i < n-1; i++ {
        idx := i

        for j := i + 1; j < n; j++ {
            if T[j].nilai > T[idx].nilai ||
                (T[j].nilai == T[idx].nilai &&
                    T[j].durasi < T[idx].durasi) {
                idx = j
            }
        }

        temp := T[i]
        T[i] = T[idx]
        T[idx] = temp
    }
}

func cariID(T TabPeserta, n int, id string) int {
    for i := 0; i < n; i++ {
        if T[i].id == id {
            return i
        }
    }
    return -1
}

func main() {
    var T TabPeserta
    var n int
    var id string

    fmt.Scan(&n)

    for i := 0; i < n; i++ {
        fmt.Scan(&T[i].id, &T[i].nama, &T[i].nilai, &T[i].durasi)
    }
    fmt.Scan(&id)
    selectionSortPeserta(&T, n)

    fmt.Println("Data setelah diurutkan:")
    for i := 0; i < n; i++ {
        fmt.Println(T[i].id, T[i].nama, T[i].nilai, T[i].durasi)
    }
    idx := cariID(T, n, id)

    if idx != -1 {
        fmt.Printf("Peserta %s (%s) berada di peringkat ke-%d\n",
            T[idx].id, T[idx].nama, idx+1)
    } else {
        fmt.Printf("Peserta dengan ID %s tidak ada dalam data peserta\n", id)
    }
}
```

##### Output
https://github.com/Maulananurmafaza/alpro-11-01/blob/main/praktikum/14-sorting/tp/lomba/lomba_output.png

#### Deskripsi
Panitia sebuah lomba coding ingin mengelola data peserta lomba. Setiap peserta memiliki ID, nama, nilai akhir tes, dan durasi pengerjaan tes (dalam menit). Panitia ingin mengurutkan data peserta menggunakan metode Selection Sort berdasarkan nilai akhir secara descending; jika nilai sama, diurutkan berdasarkan durasi pengerjaan lebih cepat (ascending). Setelah itu, panitia ingin mengetahui peringkat seorang peserta berdasarkan ID-nya menggunakan Sequential Search.

## Kesimpulan
metode sorting dan searching memiliki peran penting dalam proses pengolahan data. Insertion Sort Modifikasi digunakan untuk mengurutkan bilangan berdasarkan digit puluhan, sedangkan Selection Sort digunakan untuk mengurutkan peserta lomba berdasarkan nilai dan durasi pengerjaan. Selanjutnya, Sequential Search digunakan untuk mencari data sesuai dengan kriteria yang ditentukan. Melalui kedua soal ini, kita dapat memahami cara kerja berbagai metode pengurutan dan pencarian serta menerapkannya untuk mengolah data agar lebih teratur, sistematis, dan mudah ditemukan.