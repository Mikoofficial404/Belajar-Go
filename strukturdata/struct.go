package strukturdata

import "fmt"

// Person adalah struct (kumpulan field) untuk merepresentasikan data seseorang.
type Person struct {
	Name string
	Age  int
}

// Method (fungsi milik struct).
// Receiver-nya adalah (p Person), artinya method ini bisa dipanggil dari nilai Person.
func (p Person) Introduce() {
	fmt.Printf("Hi, I'm %s, age %d\n", p.Name, p.Age)
}

func main() {
	// 1) Inisialisasi struct dengan posisi field (positional)
	// Urutan harus sama seperti di struct: Name dulu, lalu Age.
	p1 := Person{"Alice", 25}

	// 2) Inisialisasi struct dengan nama field (named fields)
	// Lebih aman dan jelas, urutan tidak wajib.
	p2 := Person{
		Name: "Bob",
		Age:  30,
	}

	// 3) Anonymous struct (struct tanpa nama tipe)
	// Dipakai jika hanya butuh sekali pakai dan tidak perlu didefinisikan sebagai tipe.
	p3 := struct {
		Name string
		Age  int
	}{
		Name: "Charlie",
		Age:  35,
	}

	fmt.Println("p1:", p1)
	fmt.Println("p2:", p2)
	fmt.Println("p3:", p3)

	// Memanggil method struct
	p1.Introduce()
	p2.Introduce()
	// p3 tidak punya method Introduce() karena dia bukan tipe Person
}
