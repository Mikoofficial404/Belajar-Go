package operator

import "fmt"

func main() {
	//Operator assignment digunakan untuk memberikan nilai ke variabel.
	//Daftar Operator Assignment:
	//
	//Operator
	//
	//
	//Contoh
	//
	//
	//Ekuivalen dengan
	//
	//=
	//
	//
	//a = 5
	//
	//
	//-
	//
	//+=
	//
	//
	//a += 3
	//
	//
	//a = a + 3
	//
	//-=
	//
	//
	//a -= 3
	//
	//
	//a = a - 3
	//
	//*=
	//
	//
	//a *= 3
	//
	//
	//a = a * 3
	//
	///=
	//
	//
	//a /= 3
	//
	//
	//a = a / 3
	//
	//%=
	//
	//
	//a %= 3
	//
	//
	//a = a % 3
	//
	//&=
	//
	//
	//a &= 3
	//
	//
	//a = a & 3
	//
	//|=
	//
	//
	//a |= 3
	//
	//
	//a = a | 3
	//
	//^=
	//
	//
	//a ^= 3
	//
	//
	//a = a ^ 3
	//
	//<<=
	//
	//
	//a <<= 3
	//
	//
	//a = a << 3
	//
	//>>=
	//
	//
	//a >>= 3
	//
	//
	//a = a >> 3

	//Assingment Sederhana
	a := 10
	fmt.Println("Nilai Awal a : ", a)

	//// Compound assignment
	a += 3 // a = a + 3
	fmt.Println("Nilai Setelah a + 3 : ", a)

	a -= 3 // a = a - 3
	fmt.Println("Nilai Setelah a - 3 : ", a)

	a *= 2 // a = a * 2
	fmt.Println("Nilai Setelah a * 2 : ", a)

	a /= 3 // a = a / 3
	fmt.Println("Nilai Setelah a / 3 : ", a)

	a %= 4 // a = a % 4
	fmt.Println("Nilai Setelah a % 4 : ", a)

	// Bitwise assignment
	b := 12 // 1100 dalam biner
	b &= 10 // 1010 dalam biner
	fmt.Printf("Setelah b &= 10: %d (biner: %b)\n", b, b)

	b |= 5
	fmt.Printf("Setelah b |= 5: %d (biner: %b)\n", b, b)

	//multipe assignment
	x, y := 10, 20
	fmt.Println("x = %d, y = %d\n", x, y)

	// Swap values (tanpa variabel temporary)
	x, y = y, x
	fmt.Println("x = %d, y = %d\n", x, y)
}
