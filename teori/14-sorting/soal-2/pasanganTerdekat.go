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