package main

import "fmt"

const P = 5

func rataRata(nilai [5]int) float64 {
	total := 0
	for _, v := range nilai {
		total += v
	}
	return float64(total) / 5
}
func jumlahRemidial(nilai [5]int) int {
	jumlah := 0
	for _, v := range nilai {
		if v < 65 {
			jumlah++
		}
	}
	return jumlah
}
func main() {
	nilai := [5]int{70, 55, 80, 60, 90 + P}
	fmt.Println("Rata-rata:", rataRata(nilai))
	fmt.Println("Jumlah Remidial", jumlahRemidial(nilai))
	fmt.Println("Mahasiswa Remidial:")
	for i, v := range nilai {
		if v < 65 {
			fmt.Printf("Mahasiswa ke%d: %d\n", i+1, v)
		}
	}
}
