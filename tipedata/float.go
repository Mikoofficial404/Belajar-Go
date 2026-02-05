package tipedata

import "fmt"

func main() {
	var desimal float32 = 10.5
	var gravitasi float64 = 9.81

	a := 10.5
	b := 3.2

	fmt.Println("Penjumlahan:", a+b)
	fmt.Println("Pengurangan:", a-b)
	fmt.Println("Perkalian:", a*b)
	fmt.Println("Pembagian:", a/b)

	fmt.Println(desimal)
	fmt.Println(gravitasi)

	var kecepatanCahaya = 3.0e8  // 3.0 x 10^8
	var massaElektron = 9.11e-31 // 9.11 x 10^-31

	fmt.Println("Kecepatan Cahaya:", kecepatanCahaya, "m/s")
	fmt.Println("Massa Elektron:", massaElektron, "kg")
}
