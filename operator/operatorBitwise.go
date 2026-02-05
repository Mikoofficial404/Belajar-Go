package operator

import "fmt"

func main() {
	// Bilangan dalam desimal dan biner
	a := 12 // 1100 dalam biner
	b := 10 // 1010 dalam biner

	// AND bitwise
	fmt.Printf("a & b = %d (biner: %b)\n", a&b, a&b)
	// Output: 8 (biner: 1000)

	// OR bitwise
	fmt.Printf("a | b = %d (biner: %b)\n", a|b, a|b)
	// Output: 14 (biner: 1110)

	// XOR bitwise
	fmt.Printf("a ^ b = %d (biner: %b)\n", a^b, a^b)
	// Output: 6 (biner: 110)

	// AND NOT bitwise
	fmt.Printf("a &^ b = %d (biner: %b)\n", a&^b, a&^b)
	// Output: 4 (biner: 100)

	// Left shift
	c := 5 // 101 dalam biner
	fmt.Printf("c << 1 = %d (biner: %b)\n", c<<1, c<<1)
	// Output: 10 (biner: 1010) - sama dengan c * 2

	// Right shift
	fmt.Printf("c >> 1 = %d (biner: %b)\n", c>>1, c>>1)
	// Output: 2 (biner: 10) - sama dengan c / 2

	//a = 12:    1 1 0 0
	//b = 10:    1 0 1 0
	//-------------------
	//a & b:     1 0 0 0  = 8
	//a | b:     1 1 1 0  = 14
	//a ^ b:     0 1 1 0  = 6
	//a &^ b:    0 1 0 0  = 4
}
