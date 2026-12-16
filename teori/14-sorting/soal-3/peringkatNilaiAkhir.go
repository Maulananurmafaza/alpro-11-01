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