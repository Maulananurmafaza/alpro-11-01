### Tugas Minggu 14
#### Maulana Nur Mafaza
#### 109092600015

##### 1. Modus
#### Kode

```go
package main
import "fmt"

const NMAX = 1000
type tabInt [NMAX]int

func insertionSort(A *tabInt, n int) {
	var i, j, temp int
	for i = 1; i < n; i++ {
		temp = A[i]
		j = i - 1
		for j >= 0 && A[j] > temp {
			A[j+1] = A[j]
			j--
		}
		A[j+1] = temp
	}
}

func cariModus(A tabInt, n int) int {
	var modus, maxFrek, frekSekarang, i int

	modus = A[0]
	maxFrek = 1
	frekSekarang = 1

	for i = 1; i < n; i++ {
		if A[i] == A[i-1] {
			frekSekarang++
		} else {
			frekSekarang = 1
		}
		if frekSekarang > maxFrek {
			maxFrek = frekSekarang
			modus = A[i]
		}
	}
	return modus
}

func main (){
	var data tabInt
	var n, i, hasil int

	fmt.Scan(&n)
	for i = 0; i < n; i++ {
		fmt.Scan(&data[i])
	}

	insertionSort(&data, n)
	hasil = cariModus(data, n)

	fmt.Println(hasil)
}
```
##### output
https://github.com/Maulananurmafaza/alpro-11-01/blob/main/teori/14-sorting/soal-1/modus_output.png

##### 2. Pasangan Terdekat
#### Kode

```go
package main
import "fmt"

const NMAX = 1000
type tabInt [NMAX]int

func insertionSort(A *tabInt, n int) {
	var i, j, temp int
	for i = 1; i < n; i++ {
		temp = A[i]
		j = i - 1
		for j >= 0 && A[j] > temp {
			A[j+1] = A[j]
			j--
		}
		A[j+1] = temp
	}
}

func cariPasanganTerdekat(A tabInt, n int, t1, t2, minJarak *int) {
	var i, jarak int

	*t1 = A[0]
	*t2 = A[1]
	*minJarak = A[1] - A[0]

	for i = 1; i < n-1; i++ {
		jarak = A[i+1] - A[i]
		if jarak < *minJarak {
			*minJarak = jarak
			*t1 = A[i]
			*t2 = A[i+1]
		}
	}
}

func main() {
	var titik tabInt
	var n, i, titik1, titik2, jarakTerdekat int

	fmt.Scan(&n)
	for i = 0; i < n; i++ {
		fmt.Scan(&titik[i])
	}

	insertionSort(&titik, n)
	cariPasanganTerdekat(titik, n, &titik1, &titik2, &jarakTerdekat)

	fmt.Println(titik1, titik2, jarakTerdekat)
}
```
##### output
https://github.com/Maulananurmafaza/alpro-11-01/blob/main/teori/14-sorting/soal-2/pasanganTerdekat_output.png

##### 3. Peringkat Nilai Akhir
#### Kode

```go
package main
import "fmt"

const NMAX = 100

type mahasiswa struct {
	nama               string
	uts, uas, tugas    int
	nilaiAkhir         float64
}

type tabMhs [NMAX]mahasiswa

func hitungNilaiAkhir(u, a, g int) float64 {
	return 0.3*float64(u) + 0.4*float64(a) + 0.3*float64(g)
}

func insertionSort(A *tabMhs, n int) {
	var i, j int
	var temp mahasiswa

	for i = 1; i < n; i++ {
		temp = A[i]
		j = i - 1
		for j >= 0 && (A[j].nilaiAkhir < temp.nilaiAkhir || (A[j].nilaiAkhir == temp.nilaiAkhir && A[j].nama > temp.nama)) {
			A[j+1] = A[j]
			j--
		}
		A[j+1] = temp
	}
}

func main() {
	var data tabMhs
	var n, i int

	fmt.Scan(&n)
	for i = 0; i < n; i++ {
		fmt.Scan(&data[i].nama, &data[i].uts, &data[i].uas, &data[i].tugas)
		data[i].nilaiAkhir = hitungNilaiAkhir(data[i].uts, data[i].uas, data[i].tugas)
	}

	insertionSort(&data, n)

	for i = 0; i < n; i++ {
		fmt.Println(data[i].nama, data[i].nilaiAkhir)
	}
}
```
##### output
https://github.com/Maulananurmafaza/alpro-11-01/blob/main/teori/14-sorting/soal-3/peringkatNilaiAkhir_output.png