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