package operator

import "fmt"

func main() {
	a := 10
	b := 20

	fmt.Println("Penjumlahan:", a+b) // Output: 13
	fmt.Println("Pengurangan:", a-b) // Output: 7
	fmt.Println("Perkalian:", a*b)   // Output: 30
	fmt.Println("Pembagian:", a/b)   // Output: 3 (integer division)
	fmt.Println("Modulus:", a%b)     // Output: 1

	//Pembagian
	c := 10.0
	d := 3.0
	fmt.Println("Pembagian:", c/d) // Output: 3.333333...

	//	⚠️ Penting untuk Diperhatikan:
	//
	//	Integer Division: Ketika membagi dua integer, hasilnya adalah integer (bagian desimal dibuang)
	//Modulus: Hanya bisa digunakan dengan integer
	//	Tipe Data Harus Sama: Operasi harus dilakukan pada tipe data yang sama

	x := 10
	y := 3.0
	// result := a / b  // ERROR: tipe data tidak cocok
	// Solusi - Konversi tipe data
	result := float64(x) / y
	fmt.Println(result) // Output: 3.333333...

}
