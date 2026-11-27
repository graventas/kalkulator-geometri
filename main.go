package main

import "fmt"

func main() {

	var pilihan, operasi int
	var sisi, panjang, lebar float64
	var jariJari, alas, tinggi float64
	var sisiA, sisiB, sisiC float64
	var hasil float64
	var ulang bool

	ulang = true
	for ulang == true {
		fmt.Println("===KALKULATOR GEOMETRI===")
		fmt.Println("1. Persegi")
		fmt.Println("2. Persegi Panjang")
		fmt.Println("3. Segi Tiga")
		fmt.Println("4. Lingkaran")
		fmt.Println("5. Keluar")
		fmt.Scan(&pilihan)
		if pilihan == 1 {
			fmt.Println("Masukan Sisi persegi dan pilihan mode")
			fmt.Println("1. Luas")
			fmt.Println("2. Keliling")
			fmt.Scan(&sisi, &pilihan)
			if pilihan == 1 {
				hasil = sisi * sisi
			} else if pilihan == 2 {
				hasil = 4 * sisi
			} else {
				fmt.Println("hanya pilih 1 atau 2")
			}
			fmt.Println("hasil=", hasil)

		} else if pilihan == 2 {

		} else if pilihan == 3 {

		} else if pilihan == 4 {

		} else if pilihan == 5 {
			ulang = false
		} else {
			fmt.Println("Pilihan tidak valid")
		}
	}
}
