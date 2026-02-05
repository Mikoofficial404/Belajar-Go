package operator

import "fmt"

func main() {
	a := 10
	b := 20
	fmt.Println("a == b:", a == b) // Output: false
	fmt.Println("a != b:", a != b) // Output: true
	fmt.Println("a < b:", a < b)   // Output: true
	fmt.Println("a > b:", a > b)   // Output: false
	fmt.Println("a <= b:", a <= b) // Output: true
	fmt.Println("a >= b:", a >= b) // Output: false

	//Perbandingan String
	nama := "Budi"
	nama2 := "Siti"

	fmt.Println("nama == nama2:", nama == nama2) // Output: false
	fmt.Println("nama < nama2 :", nama < nama2)  // Output: true (berdasarkan urutan alfabetis)

	//📝 Catatan:
	//
	//    Perbandingan string dilakukan berdasarkan urutan leksikografis (alfabetis)
	//    Untuk membandingkan nilai, kedua operand harus memiliki tipe data yang compatible
}
