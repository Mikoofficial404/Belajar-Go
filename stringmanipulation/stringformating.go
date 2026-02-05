package stringmanipulation

//Package fmt menyediakan fungsi untuk formatting string dengan placeholder:

// %s - string
// %d - integer
// %f - float
// %t - boolean
// %v - value default
// %#v - value dengan syntax Go
// %T - tipe data

import "fmt"

func main() {
	nama := "Budi"
	usia := 25
	tinggi := 175.5
	status := true

	// Formatting dasar
	fmt.Printf("Nama: %s, Usia: %d\n", nama, usia)

	// Format dengan presisi float
	fmt.Printf("Tinggi: %.1f cm\n", tinggi) // Output: 175.5 cm

	// Format boolean
	fmt.Printf("Status: %t\n", status) // Output: Status: true

	// Untuk debug (lihat tipe data dan value)
	fmt.Printf("Detail: %#v (Tipe: %T)\n", nama, nama)
}
