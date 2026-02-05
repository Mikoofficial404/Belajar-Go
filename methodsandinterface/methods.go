package methodsandinterface

//Methods
//Method Declaration
//
//Method pada dasarnya adalah fungsi yang memiliki penerima (receiver).
//Method pada Go memungkinkan kita untuk mengasosiasikan fungsi dengan tipe data tertentu.
//Sintaks dasar method adalah:

import (
	"fmt"
	"strings"
)

// Definisikan struct
type Rectangle struct {
	width, height float64
}

type Person struct {
	Name string
	Age  int
}

// Membuat type alias untuk int
type MyInt int

// Definisikan type untuk string
type MyString string

// Method untuk menghitung luas
func (r Rectangle) Area() float64 {
	return r.width * r.height
}

// Method untuk menghitung keliling
func (r Rectangle) Perimeter() float64 {
	return 2 * (r.width + r.height)
}

//Value Receiver vs Pointer Receiver
//Go memiliki dua jenis receiver: value receiver dan pointer receiver. Perbedaan utamanya adalah pada salinan data dan kemampuan memodifikasi data.
//
//Value Receiver:
//
//    Membuat salinan dari objek
//    Tidak dapat memodifikasi nilai asli
//    Efisien untuk struct kecil

func (p Person) Birthday() {
	p.Age++
	fmt.Printf("Inside method: %s is now %d years old\n", p.Name, p.Age)
}

//Pointer Receiver:
//
//    Bekerja dengan referensi ke objek asli
//    Dapat memodifikasi nilai asli
//    Efisien untuk struct besar karena tidak membuat salinan

// Pointer receiver - mengubah data asli
func (p *Person) SetAge(age int) {
	p.Age++
	fmt.Printf("Inside method: %s is now %d years old\n", p.Name, p.Age)
}

// Method pada MyInt

func (m MyInt) Add(n MyInt) MyInt {
	return m + n
}
func (m MyInt) Square() MyInt {
	return m * m
}

// Method untuk mengubah huruf pertama menjadi kapital
func (s MyString) Capitalize() string {
	if len(s) == 0 {
		return string(s)
	}
	return strings.ToUpper(string(s[0])) + string(s[1:])
}

func main() {
	rect := Rectangle{width: 10, height: 5}
	person := Person{Name: "Alice", Age: 30}
	person1 := Person{Name: "Alice", Age: 31}
	num := MyInt(10)
	str := MyString("hello world")

	fmt.Printf("Before: %s is %d years old\n", person.Name, person.Age)
	person.Birthday()
	fmt.Printf("After: %s is %d years old\n", person.Name, person.Age)

	//Before: Alice is 30 years old
	//Inside method: Alice is now 31 years old
	//After: Alice is 30 years old

	//Pointer Receiver:
	//
	//    Bekerja dengan referensi ke objek asli
	//    Dapat memodifikasi nilai asli
	//    Efisien untuk struct besar karena tidak membuat salinan

	fmt.Printf("Before: %s is %d years old\n", person1.Name, person.Age)

	person.SetAge(person1.Age)

	fmt.Printf("After: %s is %d years old\n", person1.Name, person.Age)

	//Before: Alice is 30 years old
	//Inside method: Alice is now 31 years old
	//After: Alice is 31 years old

	//Kapan menggunakan pointer receiver:
	//
	//    Ketika method perlu memodifikasi nilai receiver
	//    Ketika receiver berisi struct yang besar (menghindari copy)
	//    Ketika receiver berisi slice, map, atau channel yang perlu dimodifikasi

	fmt.Println("Number:", num)          // Output: Number: 10
	fmt.Println("Add:", num.Add(3))      // Output: Add: 13
	fmt.Println("Square:", num.Square()) // Output: Square: 100

	fmt.Println("Original:", str)                 // Output: Original: hello world
	fmt.Println("Capitalized:", str.Capitalize()) // Output: Capitalized: Hello world
	// Panggil method
	fmt.Printf("Luas: %.2f\n", rect.Area())          // Output: Luas: 50.00
	fmt.Printf("Keliling: %.2f\n", rect.Perimeter()) // Output: Keliling: 30.00
}

//Method pada struct mirip dengan OOP dimana kita memanggil fungsi pada objek,
//namun Go bukan bahasa berorientasi objek murni.
