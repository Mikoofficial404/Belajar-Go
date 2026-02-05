package fungsi

import "fmt"

//Closure
//Closure adalah fungsi yang dapat mengakses variabel dari scope luar fungsi tersebut, bahkan setelah fungsi luar selesai dieksekusi.

// Fungsi yang mengembalikan closure
func buatPenghitung() func()int {
	angka := 0
	return func() int {
		angka++
		return angka
	}
}


// Closure untuk operasi matematika

func buatPenghitungKustom(awal int, langkah int) func() int {
	nilai := awal
	return func() int {
		nilai += langkah
		return nilai
	}
}

// Closure dengan multiple functions
func buatCounter () func() (func() int, func() int, func() int) {
	count := 0

 	increment := func() {
        count++
    }
    
    decrement := func() {
        count--
    }
    
    getValue := func() int {
        return count
    }
    
    return increment, decrement, getValue
}

func main(){

	// Contoh 1: Penghitung sederhana
	pengitung := buatPenghitung()
	penghitung2 := buatPenghitung()
	fmt.Println(pengitung()) // Output: 1
	fmt.Println(pengitung()) // Output: 2
	
	fmt.Println(penghitung2()) // Output: 1

	// Contoh 2: Penghitung kustom
	hitungGenap := buatPenghitungKustom(0,2)
	fmt.Println("\nBilangan genap:")
	for i := 0; i < 5; i++ {
		fmt.Print(hitungGenap(), " ")
	}

	// Contoh 3: Multiple operations
	inc, dec, get := buatCounter()

	inc()
	inc()
	fmt.Println("\nNilai setelah increment:", get()) // Output: 2
	
	dec()
	fmt.Println("Nilai setelah decrement:", get()) // Output: 1
}