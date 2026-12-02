# <h1 align="center">Tugas Pendahuluan Modul 13 - Find Min Max </h1>
<p align="center">[Maulana Nur Mafaza] - [109092600015]</p>

### 1. digitPuluhan

```go
package main 

import "fmt"

const NMAX = 100
type arrInt [NMAX] int

func digitPuluhan (x int) int {
	return (x / 10) % 10
}

func idxPuluhanMax(A arrInt, n int) int {
	idx := 0

	for i := 1; i < n; i++ {
		if digitPuluhan(A[i]) > digitPuluhan(A[idx]) ||
			(digitPuluhan(A[i]) == digitPuluhan(A[idx]) && A[i] > A[idx]) {
			idx = i
		}
	}
	return idx
}

func idxPuluhanMin(A arrInt, n int) int {
	idx := 0

	for i := 1; i < n; i++ {
		if digitPuluhan(A[i]) < digitPuluhan(A[idx]) ||
			(digitPuluhan(A[i]) == digitPuluhan(A[idx]) && A[i] < A[idx]) {
			idx = i
		}
	}
	return idx
}

func main() {
	var A arrInt
	var n int

	fmt.Scan(&n)

	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
	idxMax := idxPuluhanMax(A, n)
	idxMin := idxPuluhanMin(A, n)

	fmt.Printf("Digit puluhan terbesar: %d\n", A[idxMax])
	fmt.Printf("Digit puluhan terkecil: %d\n", A[idxMin])
}
```

##### Output
https://github.com/Maulananurmafaza/alpro-11-01/blob/main/praktikum/13-searching/tp/digitPuluhan/digitPuluhan_output.png

#### Deskripsi
Soal ini membahas sistem pengolahan data angka ingin mencari bilangan dengan digit puluhan (digit kedua dari kanan) terbesar dan terkecil dari sekumpulan bilangan bulat positif. Lalu aturan pemilihan misal Bilangan dengan digit puluhan terbesar; jika terdapat beberapa bilangan dengan digit puluhan terbesar yang sama, pilih bilangan yang nilainya paling besar. Lalu sebaliknya

### 2. lomba

```go
package main 
import "fmt"

const NMAX = 100
type Peserta struct {
	id, nama string
	nilai int
	durasi int
}
type TabPeserta [NMAX]Peserta

func idxTerbaik(T TabPeserta, n int) int {
    idx := 0

    for i := 1; i < n; i++ {
        if T[i].nilai > T[idx].nilai ||
            (T[i].nilai == T[idx].nilai &&
                T[i].durasi < T[idx].durasi) {
            idx = i
        }
    }
    return idx
}

func idxTerendah(T TabPeserta, n int) int {
    idx := 0

    for i := 1; i < n; i++ {
        if T[i].nilai < T[idx].nilai ||
            (T[i].nilai == T[idx].nilai &&
                T[i].durasi > T[idx].durasi) {
            idx = i
        }
    }
    return idx
}

func diatasRata(T TabPeserta, n int) int {
    total := 0

    for i := 0; i < n; i++ {
        total += T[i].nilai
    }

    rata := float64(total) / float64(n)
    jumlah := 0

    for i := 0; i < n; i++ {
        if float64(T[i].nilai) > rata {
            jumlah++
        }
    }
    return jumlah
}

func main() {
    var T TabPeserta
    var n int

    fmt.Scan(&n)

    for i := 0; i < n; i++ {
        fmt.Scan(&T[i].id, &T[i].nama,
            &T[i].nilai, &T[i].durasi)
    }

    terbaik := idxTerbaik(T, n)
    terendah := idxTerendah(T, n)
    jumlah := diatasRata(T, n)

    fmt.Println("Peserta terbaik:")
    fmt.Println(T[terbaik].id, T[terbaik].nama,
        T[terbaik].nilai, T[terbaik].durasi)

    fmt.Println("Peserta dengan nilai terendah:")
    fmt.Println(T[terendah].id, T[terendah].nama,
        T[terendah].nilai, T[terendah].durasi)

    fmt.Println("Jumlah peserta di atas rata-rata:")
    fmt.Println(jumlah)
}
```

##### Output
https://github.com/Maulananurmafaza/alpro-11-01/blob/main/praktikum/13-searching/tp/lomba/lomba_output.png

#### Deskripsi
Program ini digunakan untuk mengelola data peserta lomba coding yang terdiri dari ID, nama, nilai akhir, dan durasi pengerjaan tes. Program menentukan peserta terbaik dengan nilai tertinggi, peserta dengan nilai terendah, serta menghitung jumlah peserta yang nilainya di atas rata-rata seluruh peserta. Jika terdapat nilai yang sama, pemilihan peserta ditentukan berdasarkan durasi pengerjaan tes. Pengolahan data dilakukan menggunakan array, struct, fungsi, dan perulangan tanpa mengurutkan data peserta.

## Kesimpulan
 Dari kedua soal ini kita dapat membantu menyelesaikan permasalahan pengolahan data secara efektif. Pada soal pertama, program digunakan untuk mencari bilangan dengan digit puluhan terbesar dan terkecil berdasarkan ketentuan tertentu. Pada soal kedua, program digunakan untuk menentukan peserta lomba terbaik, peserta dengan nilai terendah, serta menghitung jumlah peserta yang nilainya di atas rata-rata. Kedua soal ini melatih pemahaman tentang penggunaan array, fungsi, perulangan, dan percabangan dalam pengolahan data tanpa harus mengurutkan seluruh data.