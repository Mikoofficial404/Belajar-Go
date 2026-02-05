package variable

import "fmt"

func main() {
	var angka int
	var desimal float64
	var teks string
	var boo bool

	var hitungan int // Zero value: 0

	hitungan++                       // Sekarang hitungan = 1
	hitungan++                       // Sekarang hitungan = 2
	fmt.Println("int:", angka)       // Output: 0
	fmt.Println("float64:", desimal) // Output: 0
	fmt.Println("string:", teks)     // Output:
	fmt.Println("bool:", boo)        // Output: false
}
