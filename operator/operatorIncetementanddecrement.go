package operator

import "fmt"

func main() {
	//⚠️ Penting:
	//
	//    Hanya Postfix: Go hanya mendukung a++ dan a--, TIDAK mendukung ++a atau --a
	//    Bukan Expression: a++ adalah statement, bukan expression
	//    Tidak Bisa Digunakan dalam Assignment: Tidak bisa b = a++

	counter := 0
	fmt.Println("Counter Awal:", counter)

	counter++
	fmt.Println("Counter Setelah ++:", counter) // 1

	counter++
	fmt.Println("Counter Setelah --:", counter) // 2

	//decrement
	nilai := 10

	nilai--
	fmt.Println("Nilai Setelah --:", nilai) // 9

	//Contoh dalam loop
	for i := 0; i < 10; i++ {
		fmt.Println(i)
	}
	//    // ❌ ERROR - Ini tidak diperbolehkan di Go
	//    // x := 5
	//    // y := ++x     // ERROR: syntax error
	//    // z := x++     // ERROR: x++ is not an expression
	//    // if x++ > 5 { // ERROR: x++ is not an expression
	//    // }

	x := 5
	x++
	y := x
	fmt.Println(x, y)
}
