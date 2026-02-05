package exam

import "fmt"

//Latihan 2:
// Buat interface Shape dengan method Area() dan Perimeter().
//  Implementasikan untuk struct Circle dan Triangle. Buat fungsi CompareArea(shape1, shape2 Shape) yang mengembalikan string penjelasan mana yang lebih besar.

type Triangle struct {
	Base, Height, A, B, C float64
}

type Shape interface {
	Area() float64
	Perimeter() float64
}

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	const PI = 3.14
	return PI * c.Radius * c.Radius

}

func (c Circle) Perimeter() float64 {
	const PI = 3.14
	return 2 * PI * c.Radius
}

func (t Triangle) Area() float64 {
	return 0.5 * t.Base * t.Height
}

func (t Triangle) Perimeter() float64 {
	return t.A + t.B + t.C
}

func CompareArea(Shape1, Shape2 Shape) string {
	area1 := Shape1.Area()
	area2 := Shape2.Area()
	if area1 > area2 {
		return "Shape 1 lebih besar"
	} else if area2 > area1 {
		return "Shape 2 lebih besar"
	} else {
		return "Shape 1 dan Shape 2 sama besar"
	}
}

func main() {
	circle := Circle{Radius: 10}
	triangle := Triangle{Base: 10, Height: 5}
	fmt.Println(CompareArea(circle, triangle))
}
