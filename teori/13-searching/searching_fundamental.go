package main 
import "fmt"

const nMax = 1000

type Tabint [nMax]int

func main(){
	var data = Tabint{18, 7, 25, 7, 12, 31}
	n := 6
	aktif := data[:n]

	fmt.Println("Jumlah Data pada Variabel Aktif Adalah :", len(aktif))
	fmt.Println("Data Aktif : ", aktif)
	fmt.Println("Data Aktif pada Index ke 3 adalah ", aktif[len(aktif)-6])
	fmt.Println("Nilai minimum", minimum(data, n))
}
func minimum(T Tabint, n int)int{
	var min, i int
	min = T[0]
	for i = 1; i < n; i++ {
		if T[i] < min {
			min = T[i]
		}
	}
	return min
}