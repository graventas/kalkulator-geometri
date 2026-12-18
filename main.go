package main

import "fmt"

func main() {
	var pilihan int
	var sisi, panjang, lebar, jarijari, alas, tinggi, s, a, b, c float64
	var hasil float64
	var ulang bool
	var nyala string
													//safe ai guys
	fmt.Print("Nyalakan kalkulator? (y/n): ")
	fmt.Scan(&nyala)
													//no no ai slop
	if nyala == "y" || nyala == "Y" {
		ulang = true
		for ulang {
			hasil = 0
			fmt.Println("=== KALKULATOR GEOMETRI ===")
			fmt.Println("1. Persegi")
			fmt.Println("2. Persegi Panjang")
			fmt.Println("3. Segitiga")
			fmt.Println("4. Lingkaran")
			fmt.Println("5. Keluar")
			fmt.Println("===========================")
			fmt.Print("Pilih = ")
			fmt.Scan(&pilihan)

			if pilihan == 1 {
				fmt.Println("Masukkan Sisi persegi dan pilihan mode:")
				fmt.Println("1. Luas")
				fmt.Println("2. Keliling")
				fmt.Print("Pilihan = ")
				fmt.Scan(&pilihan)
				fmt.Print("Sisi = ")
				fmt.Scan(&sisi)
				// jangan lupa edit kata asdos
				if pilihan == 1 {
					hasil = sisi * sisi
				} else if pilihan == 2 {
					hasil = 4 * sisi
				} else {
					fmt.Println("Hanya pilih 1 atau 2")
				}
				fmt.Printf("Hasil = %v %c%c\n", hasil, HU, HA)

			} else if pilihan == 2 {
				fmt.Println("Masukkan Panjang, Lebar persegi panjang, dan pilihan mode:")
				fmt.Println("1. Luas")
				fmt.Println("2. Keliling")
				fmt.Print("Panjang, Lebar, Pilihan = ")
				fmt.Scan(&panjang, &lebar, &pilihan)

				if pilihan == 1 {
					hasil = panjang * lebar
				} else if pilihan == 2 {
					hasil = 2 * (panjang + lebar)
				} else {
					fmt.Println("Pilih yang bener woi")
				}
				fmt.Println("Hasil =", hasil)

			} else if pilihan == 3 {
				fmt.Println("Pilih mode perhitungan Segitiga:")
				fmt.Println("1. Luas")
				fmt.Println("2. Keliling")
				fmt.Print("Pilihan = ")
				fmt.Scan(&pilihan)

				if pilihan == 1 {
					fmt.Print("Masukkan Alas dan Tinggi Segitiga: ")
					fmt.Scan(&alas, &tinggi)
					hasil = 0.5 * alas * tinggi

				} else if pilihan == 2 {
					fmt.Println("1. Segitiga sembarang")
					fmt.Println("2. Segitiga sama kaki")
					fmt.Println("3. Segitiga sama sisi")
					fmt.Print("Pilih jenis segitiga = ")
					fmt.Scan(&pilihan)

					if pilihan == 1 {
						fmt.Print("Masukkan masing-masing panjang sisi (a b c): ")
						fmt.Scan(&a, &b, &c)
						hasil = a + b + c
					} else if pilihan == 2 {
						fmt.Print("Masukkan panjang sisi sama kaki dan alas (s alas): ")
						fmt.Scan(&s, &alas)
						hasil = (2 * s) + alas
					} else if pilihan == 3 {
						fmt.Print("Masukkan panjang sisi: ")
						fmt.Scan(&s)
						hasil = 3 * s
					} else {
						fmt.Println("Pilih yang bener woi")
					}
				} else {
					fmt.Println("Pilih yang bener woi")
				}
				fmt.Println("Hasil =", hasil)

			} else if pilihan == 4 {
				fmt.Println("Masukkan Jari-jari lingkaran dan pilihan mode:")
				fmt.Println("1. Luas")
				fmt.Println("2. Keliling")
				fmt.Print("Jari-jari, Pilihan = ")
				fmt.Scan(&jarijari, &pilihan)

				if pilihan == 1 {
					hasil = 3.14 * (jarijari * jarijari)
				} else if pilihan == 2 {
					hasil = 2 * 3.14 * jarijari
				} else {
					fmt.Println("Pilih yang bener woi")
				}
				fmt.Println("Hasil =", hasil)

			} else if pilihan == 5 {
				fmt.Println("Kalkulator dimatikan.")
				break
			} else {
				fmt.Println("Pilihan tidak valid")
			}

			fmt.Print("Balik ke menu? (y/n): ")
			fmt.Scan(&nyala)
			if nyala != "y" && nyala != "Y" {
				ulang = false
				fmt.Println("Kalkulator dimatikan.")
			}
		}
	} else {
		fmt.Println("Kalkulator mati")
	}
}
