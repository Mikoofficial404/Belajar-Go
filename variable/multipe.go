package variable

import "fmt"

func main() {
	// Cara 1: Multiple var dengan tipe sama

	var x, y, z int = 1, 2, 3
	fmt.Println(x, y, z) // 1,2,3

	// Cara 2: Multiple var dengan tipe berbeda
	var (
		nama   string  = "Budi"
		umur   int     = 25
		tinggi float64 = 170.05
	)
	fmt.Println(nama, umur, tinggi)

	// Cara 3: Short declaration multiple
	a, b, c := 10, 20, 30
	fmt.Println(a, b, c)

	// Cara 4: Multiple dengan tipe berbeda (short)
	nama2, umur2 := "Budi", 25
	fmt.Println(nama2, umur2)

	//Multiple Constant Declarations:
	const (
		//Konstanta dengan iota (Auto-increment):
		Senin  = iota + 1
		Selasa = 2
		Rabu   = 3
		Kamis  = 4
		Jumat  = 5
		Sabtu  = 6
		Minggu = 7
	)

	println("Hari", Kamis, Jumat, Sabtu, Minggu)
	println("Hari", Senin, Selasa, Rabu)

	//Multiple Assignment:
	// Swap nilai tanpa variabel temporary
	d, e := 10, 20
	fmt.Println(d, e)

	d, e = e, d
	fmt.Println(d, e)
	
}
