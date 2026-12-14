package main

import "fmt"

func main() {

	var pilihan int
	var sisi, panjang, lebar float64
	var hasil float64
	var ulang bool
	var nyala string

	fmt.Print("nyalakan kalkulator? (y/n)")
	fmt.Scan(&nyala)
	if nyala == "y" {
		ulang = true
		for ulang == true {
			fmt.Println("===KALKULATOR GEOMETRI===")
			fmt.Println("1. Persegi")
			fmt.Println("2. Persegi Panjang")
			fmt.Println("3. Segi Tiga")
			fmt.Println("4. Lingkaran")
			fmt.Println("5. Keluar")
			fmt.Println("=========================")
			fmt.Print("pilih=")
			fmt.Scan(&pilihan)
			if pilihan == 1 {
				fmt.Println("Masukan Sisi persegi dan pilihan mode")
				fmt.Println("1. Luas")
				fmt.Println("2. Keliling")
				fmt.Print("Sisi,Pilihan=")
				fmt.Scan(&sisi, &pilihan)
				if pilihan == 1 {
					hasil = sisi * sisi
				} else if pilihan == 2 {
					hasil = 4 * sisi
				} else {
					fmt.Println("hanya pilih 1 atau 2")
				}
				fmt.Println("hasil=", hasil)
				fmt.Print("balik kemenu? (y/n)")
				fmt.Scan(&nyala)

			} else if pilihan == 2 {
				fmt.Println("Masukan Panjang dan Lebar persegi panjang dan pilihan mode")
				fmt.Println("1. Luas")
				fmt.Println("2. Keliling")
				fmt.Print("Panjang, Lebar, Pilihan=")
				fmt.Scan(&panjang, &lebar, &pilihan)
				if pilihan == 1 {
					hasil = panjang * lebar
				} else if pilihan == 2 {
					hasil = 2 * (panjang + lebar)
				} else {
					fmt.Println("pilih yang bener woi")
				}
				fmt.Println("hasil=", hasil)
				fmt.Print("balik kemenu? (y/n)")
				fmt.Scan(&nyala)

			} else if pilihan == 3 {
				//isi rumus segitiga disini yan
			} else if pilihan == 4 {
				// isi rumus lingkaran disini yan
			} else if pilihan == 5 {
				ulang = false
			} else {
				fmt.Println("Pilihan tidak valid")
				ulang = false
			}
		}
	} else {
		fmt.Println("kalkulator mati")
	}
}
