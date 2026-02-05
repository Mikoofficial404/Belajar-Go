package fungsi

import "fmt"

// Fungsi untuk menjumlahkan angka dalam jumlah tidak terbatas
func jumlah(angka ...int) int {
	total := 0
	for _, nilai := range angka {
		total += nilai
	}
	return total
}	

// Variadic dengan parameter lain
func tampilkanInfo (nama string, hobi ...string){
	fmt.Println("Nama:", nama)
	fmt.Println("Hobi")
	for i , h := range hobi {
		fmt.Printf("  %d. %s\n", i+1, h)
	}
}

func fungsi(){
	 // Memanggil dengan jumlah argument berbeda
    fmt.Println(jumlah(1, 2, 3))           // Output: 6
    fmt.Println(jumlah(5, 10, 15, 20))     // Output: 50
    fmt.Println(jumlah())                   // Output: 0

	//passing slice
	angka := []int{1,2,3,4,5}
	fmt.Println(jumlah(angka...)) // Output: 15

	fmt.Println()
	tampilkanInfo("Andi", "Membaca", "Gaming", "Coding")
}