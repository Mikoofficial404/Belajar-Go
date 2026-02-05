package tipedata

import "fmt"

func main() {
	var sudahMenikan bool = true
	var lulusUjian bool = false

	umur := 25

	dewasa := umur >= 18
	remaja := umur >= 13 && umur < 18

	a := true
	b := false

	fmt.Println(" a AND b =", a && b) // false
	fmt.Println(" a OR b =", a || b)  // true
	fmt.Println("!a =", !a)           //false
	fmt.Println("!b =", !b)           //true

	fmt.Println("Umur:", umur)
	fmt.Println("Dewasa", dewasa)
	fmt.Println("Remaja", remaja)

	fmt.Println("Sudah menikan:", sudahMenikan)
	fmt.Println("Lulus ujian:", lulusUjian)
}
