package tipedata

import "fmt"

func main() {
	var c1 complex64 = 1 + 2i
	var c2 complex128 = 5 + 12i
	// Cara 1: Literal
	c3 := 3 + 4i

	// Cara 2: Menggunakan fungsi complex()
	c4 := complex(5, 12)

	c5 := 1 + 2i
	c6 := 3 + 4i

	fmt.Println("Penjumlahan:", c5+c6)
	fmt.Println("Pengurangan:", c5-c6)
	fmt.Println("Perkalian:", c5*c6)
	fmt.Println("Pembagian:", c5/c6)

	fmt.Println("Complex 1:", c1)
	fmt.Println("Complex 2:", c2)
	fmt.Println("Complex 3:", c3)
	fmt.Println("Complex 4:", c4)
}
