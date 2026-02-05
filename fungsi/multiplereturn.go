package fungsi

import "fmt"

// Multiple Return Values
//
// Go memungkinkan fungsi mengembalikan lebih dari satu nilai. Ini adalah fitur yang sangat berguna dan sering digunakan untuk error handling.
// Contoh 4: Multiple Return Values
func bagi(a, b float64) (float64, string) {
	if b == 0 {
		return 0, "Error: Pembagian dengan nol"
	}
	return a / b, "success"
}

// Fungsi mengembalikan hasil dan sisa pembagian
func bagiSisa(a, b int) (int, int) {
	hasil := a / b
	sisa := a % b
	return hasil, sisa
}

// Mengabaikan Return Value dengan Underscore (_)
func dapatkanInfo() (string, int, bool) {
	return "Golang", 2024, true
}
func main() {
	hasil1, pesan1 := bagi(10, 2)
	fmt.Printf("Hasil: %.2f, Status: %s\n", hasil1, pesan1)
	hasil2, pesan2 := bagi(10, 0)
	fmt.Printf("Hasil: %.2f, Status: %s\n", hasil2, pesan2)

	h, s := bagiSisa(17, 5)
	fmt.Printf("17 ÷ 5 = %d sisa %d\n", h, s)

	nama, _, _ := dapatkanInfo()
	fmt.Println(nama) // Output: Golang

	// Ambil nama dan tahun, abaikan boolean
	nama2, tahun, _ := dapatkanInfo()
	fmt.Printf("%s - %d\n", nama2, tahun) // Output: Golang - 2024
}
