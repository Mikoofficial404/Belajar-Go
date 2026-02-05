package fungsi

import "fmt"

//Recursive function adalah fungsi yang memanggil dirinya sendiri. Berguna untuk masalah yang
// dapat dipecah menjadi sub-masalah yang lebih kecil.


func faktorial (n int) int {
	if n == 0 || n == 1 {
		return 1
	}
	return n * faktorial(n-1)
}

// Deret Fibonacci
func fibonacci(n int) int {
	if n <= 1 {
		return n
	}
	return fibonacci(n-1) + fibonacci(n-2)
}

// Menghitung pangkat
func pangkat(base, exp int) int {
	if exp == 0 {
		return 1
	}
	return base * pangkat(base, exp-1)
}
// Menghitung jumlah digit 
func jumlahDigit(n int) int {
	if n == 0 {
		return 0
	}
	return (n % 10) + jumlahDigit(n / 10)
}


//Membalik string

func balikString(s string) string {
	if len(s) == 0 {
		return ""
	}
	return balikString(s[1:]) + string(s[0])
}

func main (){
	//Faktorial
	fmt.Println("Faktorial 5:", faktorial(5)) // Output: 120

	//Fibonacci
	fmt.Print("Deret Fibonacci 10 angka pertama: ")
	for i := 0; i < 10; i++ {
		fmt.Printf("%d ", fibonacci(i))
	}
	fmt.Println()

	//Pangkat
	fmt.Println("2 pangkat 5:", pangkat(2,5)) // Output: 32

	//Jumlah Digit
	fmt.Println("Jumlah digit dari 12345:", jumlahDigit(12345)) // Output: 15

	//Membalik String
	fmt.Println("Membalik string 'Golang':", balikString("Golang")) // Output: gnaloG
}