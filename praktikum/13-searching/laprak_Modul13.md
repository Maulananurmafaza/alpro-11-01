# <h1 align="center">Laporan Praktikum Modul 13 - Find Min Max </h1>
<p align="center">[Maulana Nur Mafaza] - [109092600015]</p>

## Dasar Teori

### A. Find Min Max
metode dalam pemrograman untuk mencari nilai terkecil (minimum) dan nilai terbesar (maksimum) dari sekumpulan data.

## Guided

### 1. minMax.go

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
 mencari nilai terkecil dan terbesar dari sejumlah N bilangan bulat yang disimpan dalam array, beserta indeksnya. Selain itu, program juga harus mencari nilai terkecil kedua dan nilai terbesar kedua. Nilai terkecil kedua adalah nilai terkecil yang lebih besar dari nilai terkecil, sedangkan nilai terbesar kedua adalah nilai terbesar yang lebih kecil dari nilai terbesar. Jika nilai tersebut tidak ada (misalnya semua elemen bernilai sama), tampilkan "tidak ada".

 ## Unguided

### 1. penonton.go

```go
package main

import "fmt"

const NMAX = 100

type Penonton struct {
    ID, NomorKursi int
    Nama           string
}
type arrPenonton [NMAX]Penonton

func idxGanjilMin(T arrPenonton, n int) int {
    idx := -1

    for i := 0; i < n; i++ {
        if T[i].NomorKursi%2 != 0 &&
            (idx == -1 || T[i].NomorKursi < T[idx].NomorKursi) {
            idx = i
        }
    }

    return idx
}

func idxGenapMax(T arrPenonton, n int) int {
    idx := -1

    for i := 0; i < n; i++ {
        if T[i].NomorKursi%2 == 0 &&
            (idx == -1 || T[i].NomorKursi > T[idx].NomorKursi) {
            idx = i
        }
    }

    return idx
}

func cetakPenonton(p Penonton) {
    fmt.Printf("ID: %d | Nama: %s | Kursi: %d\n",
        p.ID, p.Nama, p.NomorKursi)
}

func main() {
    var T arrPenonton
    var n int

    fmt.Scan(&n)

    for i := 0; i < n; i++ {
        fmt.Scan(&T[i].ID, &T[i].Nama, &T[i].NomorKursi)
    }

    idxGanjil := idxGanjilMin(T, n)
    idxGenap := idxGenapMax(T, n)
    fmt.Println("=== KURSI GANJIL (NOMOR TERKECIL) ===")

    if idxGanjil == -1 {
        fmt.Println("Tidak ada penonton kursi ganjil")
    } else {
        cetakPenonton(T[idxGanjil])
    }
    fmt.Println("=== KURSI GENAP (NOMOR TERBESAR) ===")

    if idxGenap == -1 {
        fmt.Println("Tidak ada penonton kursi genap")
    } else {
        cetakPenonton(T[idxGenap])
    }
}
```

##### Output
https://github.com/Maulananurmafaza/alpro-11-01/blob/main/praktikum/13-searching/unguided/penonton_output.png

#### Deskripsi
meminta program untuk menentukan penonton dengan nomor kursi ganjil terkecil dan penonton dengan nomor kursi genap terbesar. Data penonton terdiri dari ID, nama, dan nomor kursi yang disimpan dalam array. Program menampilkan data kedua penonton tersebut, termasuk ID, nama, dan nomor kursi. Jika tidak ada penonton pada salah satu jenis kursi, program menampilkan pesan bahwa penonton tersebut tidak ada.

## Kesimpulan
metode Find Min Max digunakan untuk mencari nilai terkecil dan terbesar dari sekumpulan data menggunakan array. Pada soal pertama, metode ini digunakan untuk menemukan nilai terkecil, terbesar, serta nilai terkecil kedua dan terbesar kedua beserta indeksnya. Pada soal kedua, metode ini digunakan untuk menentukan penonton dengan nomor kursi ganjil terkecil dan nomor kursi genap terbesar.

## Referensi
1. The Go Authors. (n.d.). A Tour of Go: Arrays. Go.dev. https://go.dev/tour/moretypes/6
2. The Go Authors. (n.d.). A Tour of Go: Slices. Go.dev. https://go.dev/tour/moretypes/7
3. The Go Authors. (n.d.). Go Documentation. Go.dev. https://go.dev/doc/