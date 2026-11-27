package main

import "fmt"

func main() {
    var pilihan, operasi int
    var sisi, panjang, lebar float64
    var jariJari, alas, tinggi float64
    var sisiA, sisiB, sisiC float64
    var hasil float64
    fmt.Println("===KALKULATOR GEOMETRI===")
    fmt.Println("1. Persegi")
    fmt.Println("2. Persegi Panjang")
    fmt.Println("3. Segi Tiga")
    fmt.Println("4. Lingkaran")
    fmt.Scan(&pilihan)
    if pilihan == 1 {
    } else if pilihan == 2 {
    } else if pilihan == 3 {
    } else if pilihan == 4 {
    } else {
        fmt.Println("Pilihan tidak valid")
    }
}
