package methodsandinterface

import "fmt"

// printAnything menerima parameter bertipe empty interface
// sehingga bisa menerima nilai dari tipe data apa pun
func printAnything(v interface{}) {
	fmt.Println(v)
}

// demoInterface menunjukkan penggunaan empty interface
// di dalam map untuk menyimpan berbagai tipe data
func demoInterface() {
	// map dengan value bertipe interface{}
	// memungkinkan menyimpan tipe data berbeda
	data := map[string]interface{}{
		"name":    "John",
		"age":     30,
		"active":  true,
		"score":   95.5,
		"hobbies": []string{"reading", "swimming"},
	}

	// Iterasi map dan menampilkan nilai serta tipe datanya
	for key, value := range data {
		fmt.Printf("%s: %v (%T)\n", key, value, value)
	}
}

func main() {
	// Contoh penggunaan empty interface pada fungsi
	printAnything(42)             // int
	printAnything("hello")        // string
	printAnything(3.14)           // float64
	printAnything(true)           // bool
	printAnything([]int{1, 2, 3}) // slice

	// struct anonim
	printAnything(struct {
		Name string
		Age  int
	}{
		Name: "Alice",
		Age:  30,
	})

	fmt.Println("\nDemo map dengan empty interface:")
	demoInterface()
}

//Empty interface berguna untuk:
//
//    Fungsi yang dapat menerima parameter dengan tipe apa pun
//    Struktur data yang dapat menyimpan elemen dengan tipe berbeda
//   	(seperti map dengan interface{} as value)
