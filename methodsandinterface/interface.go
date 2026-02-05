package methodsandinterface

import "fmt"

//Interface Definition
//
//Interface adalah tipe data abstrak yang mendefinisikan sekumpulan method signatures. Interface berfungsi sebagai kontrak yang menyatakan apa yang dapat dilakukan oleh suatu tipe, bukan bagaimana cara melakukannya.
//
//Sintaks dasar mendefinisikan interface:

type Animal interface {
	Speak() string
	Move() string
}

type Dog struct {
	Name string
}

func (d Dog) Speak() string {
	return "Woof!"
}

func (d Dog) Move() string {
	return "Running..."
}

// Implementasi untuk Cat
type Cat struct {
	Name string
}

func (c Cat) Speak() string {
	return "Meow!"
}

func (c Cat) Move() string {
	return "Walk"
}

func main() {
	var animal Animal

	// Mengisi dengan tipe Dog
	animal = Dog{Name: "Buddy"}
	fmt.Printf("Dog says: %s and %ss\n", animal.Speak(), animal.Move())

	// Mengisi dengan tipe Cat
	animal = Cat{Name: "Whiskers"}
	fmt.Printf("Cat says: %s and %ss\n", animal.Speak(), animal.Move())
}
