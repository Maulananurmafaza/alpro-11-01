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