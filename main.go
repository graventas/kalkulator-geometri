package main

import "fmt"

func main() {

	var pilihan int
	var sisi,panjang,lebar,jarijari,alas,tinggi,s float64
	var hasil float64
	var ulang bool
	var nyala string

	fmt.Print("nyalakan kalkulator? (y/n)")
	fmt.Scan(&nyala)
	if nyala == "y"{
	ulang = true
	for ulang == true {
		fmt.Println("===KALKULATOR GEOMETRI===")
		fmt.Println("1. Persegi")
		fmt.Println("2. Persegi Panjang")
		fmt.Println("3. Segitiga")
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
			fmt.Scan(&panjang,&lebar,&pilihan)
			if pilihan == 1 {
				hasil = panjang * lebar
			} else if pilihan == 2 {
				hasil= 2 * (panjang + lebar)
			} else {
				fmt.Println("pilih yang bener woi")
			}
			fmt.Println("hasil=", hasil)
			fmt.Print("balik kemenu? (y/n)")
			fmt.Scan(&nyala)

		} else if pilihan == 3 {
			fmt.Println("Masukan Jari Jari dan Lebar persegi panjang dan pilihan mode")
			fmt.Println("1. Luas")
			fmt.Println("2. Keliling")
			fmt.Print("Pilihan=")
			fmt.Scan(&pilihan)
			if pilihan == 1 {
				fmt.Println("Masukan Alas dan Tinggi Segitiga")
				fmt.Scan(&alas,&tinggi)
					hasil = 0.5 * alas * tinggi
				
			} else if pilihan == 2 
			    fmt.Println("1. Segitiga sembarang")
				fmt.Println("2. Segitiga sama sisi")
				fmt.Println("3. Segitiga sama kaki")
				fmt.scan(&pilihan)
				if pilihan == 1 
				printIn("Masukkan masing masing panjang sisi")
				fmt.scan(&a,&b,&c)
					hasil = a + b + c
				} else if pilihan == 2 {
				printIn("Masukkan dua sisi sama panjang dan alas")
				fmt.scan(&s,&alas)
					hasil = 0.5 * alas * s
				} else if pilihan == 3 {
				printIn("Masukkan ketiga sisi sama panjang")
				fmt.scan(&s)
					hasil = 3 & s
				} else {
				fmt.Println("pilih yang bener woi")
				}
				
				} else {
				fmt.Println("pilih yang bener woi")
				}
			fmt.Println("hasil=", hasil)
			fmt.Print("balik kemenu? (y/n)")
			fmt.Scan(&nyala)

		} else if pilihan == 4 {
			fmt.Println("Masukan Panjang dan Lebar persegi panjang dan pilihan mode")
			fmt.Println("1. Luas")
			fmt.Println("2. Keliling")
			fmt.Print("Jari Jari, Pilihan=")
			fmt.Scan(&jarijari,&pilihan)
			if pilihan == 1 {
				hasil = 3.14 * (jarijari * jarijari)
			} else if pilihan == 2 {
				hasil= 2 * 3.14 * jarijari
			} else {
				fmt.Println("pilih yang bener woi")
			}
			fmt.Println("hasil=", hasil)
			fmt.Print("balik kemenu? (y/n)")
			fmt.Scan(&nyala)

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
