package strukturdata

import "fmt"

func main() {
	// =================================
	// Konsep Dasar Array
	// Array adalah struktur data yang menyimpan
	// kumpulan elemen dengan tipe data yang sama
	// dan ukuran tetap.
	// =================================

	// Deklarasi array dengan 5 elemen bertipe int
	var numbers [5]int

	fmt.Println(numbers) // default value: [0 0 0 0 0]

	// ---------------------------------
	// Inisialisasi Array
	// ---------------------------------

	// Cara 1: jumlah elemen ditentukan
	var fruits = [3]string{"apple", "banana", "orange"}

	// Cara 2: jumlah elemen dihitung compiler
	cars := [...]string{"Toyota", "Honda", "BMW"}

	fmt.Println(fruits[0]) // Output: apple
	fruits[1] = "grape"    // Mengubah nilai elemen

	fmt.Println(cars)

	// ---------------------------------
	// Array Multidimensi
	// ---------------------------------

	var matrix = [2][3]int{
		{1, 2, 3},
		{4, 5, 6},
	}

	fmt.Println(matrix)

	// ---------------------------------
	// Iterasi Array
	// ---------------------------------

	// Menggunakan for biasa
	for i := 0; i < len(fruits); i++ {
		fmt.Println(fruits[i])
	}

	// Menggunakan range
	for index, value := range fruits {
		fmt.Println(index, value)
	}
}
