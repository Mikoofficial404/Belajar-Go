package methodsandinterface

import "fmt"

// Shape adalah interface yang mendefinisikan
// method yang harus dimiliki oleh semua bangun datar
type Shape interface {
	Area() float64
	Perimeter() float64
}

// Rectangle merepresentasikan bangun datar persegi panjang
type Rectangle struct {
	Width  float64
	Height float64
}

// Circle merepresentasikan bangun datar lingkaran
type Circle struct {
	Radius float64
}

// Area menghitung luas lingkaran
// Rumus: π * r * r
func (c Circle) Area() float64 {
	return 3.14 * c.Radius * c.Radius
}

// Perimeter menghitung keliling lingkaran
// Rumus: 2 * π * r
func (c Circle) Perimeter() float64 {
	return 2 * 3.14 * c.Radius
}

// Area menghitung luas persegi panjang
// Rumus: panjang * lebar
func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

// Perimeter menghitung keliling persegi panjang
// Rumus: 2 * (panjang + lebar)
func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

// DescribeShape menerima parameter bertipe Shape
// sehingga bisa digunakan untuk Circle maupun Rectangle
func DescribeShape(s Shape) {
	fmt.Printf("Area: %.2f\n", s.Area())
	fmt.Printf("Perimeter: %.2f\n", s.Perimeter())
}

func main() {
	// Membuat objek Circle
	circle := Circle{Radius: 5}

	// Membuat objek Rectangle
	rectangle := Rectangle{Width: 4, Height: 3}

	fmt.Println("Circle:")
	DescribeShape(circle)

	fmt.Println("\nRectangle:")
	DescribeShape(rectangle)
}
