package methodsandinterface

import "fmt"

//
// ===============================
// 1️⃣ APA ITU INTERFACE COMPOSITION?
// ===============================
//
// Interface composition adalah teknik menggabungkan beberapa interface kecil
// menjadi satu interface yang lebih besar.
//
// Tujuannya:
// - Memecah perilaku menjadi interface kecil
// - Menggabungkannya sesuai kebutuhan
// - Menghindari interface yang terlalu besar
//

// ---------------------------------
// Interface kecil (single responsibility)
// ---------------------------------

// Animal berisi perilaku dasar makhluk hidup
type Animal interface {
	Eat()
	Sleep()
	Speak()
}

// Mover berisi perilaku bergerak
type Mover interface {
	Move()
}

// ---------------------------------
// Interface Composition
// ---------------------------------
//
// AdvancedAnimal adalah interface komposit.
// Artinya: AdvancedAnimal = Animal + Mover
//
// Siapa pun yang ingin dianggap sebagai AdvancedAnimal
// HARUS mengimplementasikan SEMUA method di:
// - Animal
// - Mover
type AdvancedAnimal interface {
	Animal
	Mover
}

// ---------------------------------
// Implementasi Struct
// ---------------------------------

// Cat adalah struct konkret
type Cat struct {
	Name string
}

// Eat mengimplementasikan Animal.Eat
func (c Cat) Eat() {
	fmt.Printf("%s sedang makan\n", c.Name)
}

// Sleep mengimplementasikan Animal.Sleep
func (c Cat) Sleep() {
	fmt.Printf("%s sedang tidur\n", c.Name)
}

// Speak mengimplementasikan Animal.Speak
func (c Cat) Speak() {
	fmt.Printf("%s berkata: Meow!\n", c.Name)
}

// Move mengimplementasikan Mover.Move
func (c Cat) Move() {
	fmt.Printf("%s berjalan dengan anggun\n", c.Name)
}

// ---------------------------------
// Fungsi dengan Interface Komposit
// ---------------------------------
//
// Fungsi ini menerima AdvancedAnimal,
// artinya bisa menerima tipe apa pun
// yang memenuhi kontrak interface tersebut.
func DoAllActivities(a AdvancedAnimal) {
	a.Eat()
	a.Move()
	a.Speak()
	a.Sleep()
}

func main() {
	cat := Cat{Name: "Whiskers"}

	// Cat bisa langsung digunakan sebagai AdvancedAnimal
	// tanpa deklarasi eksplisit "implements"
	DoAllActivities(cat)
}
