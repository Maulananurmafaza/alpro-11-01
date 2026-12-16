package main
import "fmt"

const NMAX int = 50
type mataKuliah struct {
	kodeMK int
	sks int
	nama string 
	kelas string
}

type tabMK [NMAX]mataKuliah

func sortByKodeMK(T *tabMK, n int) {
	var i, j, minIdx int
	var temp mataKuliah

	for i = 0; i < n-1; i++ {
		minIdx = i
		for j = i + 1; j < n; j++ {
			if T[j].kodeMK < T[minIdx].kodeMK {
				minIdx = j
			}
		}
		temp = T[i]
		T[i] = T[minIdx]
		T[minIdx] = temp
	}
}

func cetakJadwal(T tabMK, n int) {
	var i int
	fmt.Println("Daftar Mata Kuliah")
	for i = 0; i < n; i++ {
		fmt.Printf("%d %s %d SKS %s\n", T[i].kodeMK, T[i].nama, T[i].sks, T[i].kelas)
	}
}

func binarySearchKode (T tabMK, n int, kodeCari int) int {
	var kiri, kanan, tengah int
	kiri = 0
	kanan = n - 1

	for kiri <= kanan {
		tengah = (kiri + kanan) / 2
		if T[tengah].kodeMK == kodeCari {
			return tengah
		} else if T[tengah].kodeMK < kodeCari {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}
	return -1
}

func prosesQuery (T tabMK, n int, q int) {
	var i, kodeCari, idx int
	fmt.Println("Hasil Pencarian")
	for i = 0; i < q; i++ {
		fmt.Scan(&kodeCari)
		idx = binarySearchKode(T, n, kodeCari)
		if idx != -1 {
			fmt.Printf("%d %s: %d SKS - Kelas %s\n", T[idx].kodeMK, T[idx].nama, T[idx].sks, T[idx].kelas)
		} else {
			fmt.Printf("%d: Kode MK tidak ditemukan\n", kodeCari)
		}
	}
}

func main (){
	var T tabMK
	var n, q, i int

	fmt.Scan(&n, &q)

	for i = 0; i < n; i++ {
		fmt.Scan(&T[i].kodeMK, &T[i].nama, &T[i].sks, &T[i].kelas)
	}
	sortByKodeMK(&T, n)
	cetakJadwal(T, n)
	prosesQuery(T, n, q)
}