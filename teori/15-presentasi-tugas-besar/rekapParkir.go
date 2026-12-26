package main
import "fmt"

const NMAX int = 100

type RiwayatParkir struct {
	jenisKendaraan string
	durasiAsli     float64
	durasiHitung   int
	biaya          int
}

func tampilkanBukti(kendaraan string, durasi float64, jam int, biaya int) {
	fmt.Println("\n======================")
	fmt.Println("     BUKTI PARKIR")
	fmt.Println("======================")
	fmt.Println("Jenis kendaraan:", kendaraan)
	fmt.Println("Durasi parkir:", durasi, "jam")
	fmt.Println("Durasi dihitung:", jam, "jam")
	fmt.Println("Biaya parkir: Rp", biaya)
	fmt.Println("======================")
}

func tampilkanRiwayat(data [NMAX]RiwayatParkir, jumlah int) {
	fmt.Println("\n====================================================")
	fmt.Println("              DAFTAR RIWAYAT PARKIR")
	fmt.Println("====================================================")

	for i := 0; i < jumlah; i++ {
		fmt.Printf("%d. %s | Durasi: %.1f jam (Dihitung: %d jam) | Biaya: Rp %d\n",
			i+1,
			data[i].jenisKendaraan,
			data[i].durasiAsli,
			data[i].durasiHitung,
			data[i].biaya)
	}
	fmt.Println("====================================================")
}

func sortingParkir(data *[NMAX]RiwayatParkir, jumlah int) {
	for i := 0; i < jumlah-1; i++ {
		for j := i + 1; j < jumlah; j++ {
			if data[i].biaya < data[j].biaya {
				temp := data[i]
				data[i] = data[j]
				data[j] = temp
			}
		}
	}
}

func tampilkanRekap(motor, mobil, total, pendapatan int) {
	fmt.Println("\n============================")
	fmt.Println("        REKAP PARKIR")
	fmt.Println("============================")
	fmt.Println("Jumlah motor:", motor)
	fmt.Println("Jumlah mobil:", mobil)
	fmt.Println("Total kendaraan:", total)
	fmt.Println("Pendapatan parkir: Rp", pendapatan)
	fmt.Println("============================")
}

func main() {
	var kendaraan string
	var durasi float64
	var tarifAwal, tarifBerikutnya int
	var tarifMaksimum int
	var biayaParkir int
	var jumlahKendaraan int
	var jumlahMotor, jumlahMobil int
	var totalPendapatan int

	var daftarRiwayat [NMAX]RiwayatParkir

	fmt.Println("=========================")
	fmt.Println("   SISTEM TARIF PARKIR")
	fmt.Println("=========================")

	fmt.Print("Masukkan jumlah kendaraan: ")
	fmt.Scan(&jumlahKendaraan)

	for i := 1; i <= jumlahKendaraan; i++ {
		fmt.Println("\nKendaraan ke-", i)
		fmt.Println("Jenis kendaraan:")
		fmt.Println("1. Motor")
		fmt.Println("2. Mobil")
		fmt.Print("Pilih kendaraan: ")
		fmt.Scan(&kendaraan)

		if kendaraan == "1" {
			kendaraan = "Motor"
			tarifAwal = 2000
			tarifBerikutnya = 1000
			tarifMaksimum = 10000
			jumlahMotor++
		} else if kendaraan == "2" {
			kendaraan = "Mobil"
			tarifAwal = 5000
			tarifBerikutnya = 3000
			tarifMaksimum = 25000
			jumlahMobil++
		} else {
			fmt.Println("Jenis kendaraan tidak valid!")
			i--
			continue
		}

		for {
			fmt.Print("Durasi parkir (jam): ")
			fmt.Scan(&durasi)

			if durasi > 0 {
				break
			}
			fmt.Println("Durasi parkir harus lebih dari 0!")
		}

		jam := int(durasi)
		if durasi > float64(jam) {
			jam++
		}

		if jam == 1 {
			biayaParkir = tarifAwal
		} else {
			biayaParkir = tarifAwal + ((jam - 1) * tarifBerikutnya)
		}

		if biayaParkir > tarifMaksimum {
			biayaParkir = tarifMaksimum
		}

		totalPendapatan += biayaParkir

		daftarRiwayat[i-1] = RiwayatParkir{
			jenisKendaraan: kendaraan,
			durasiAsli:     durasi,
			durasiHitung:   jam,
			biaya:          biayaParkir,
		}
		tampilkanBukti(kendaraan, durasi, jam, biayaParkir)
	}

	sortingParkir(&daftarRiwayat, jumlahKendaraan)
	tampilkanRiwayat(daftarRiwayat, jumlahKendaraan)
	tampilkanRekap(jumlahMotor, jumlahMobil, jumlahKendaraan, totalPendapatan)
}