package methodsandinterface

import "fmt"

func main() {

	var i interface{} = "Hello World"
	// Type assertion untuk string

	s, ok := i.(string)
	if ok {
		fmt.Printf("i adalah string: %q\n", s) // Output: i adalah string: "hello"
	} else {
		fmt.Println("i bukan string")
	}

	// Type assertion untuk float
	f, ok := i.(float64)
	if ok {
		fmt.Printf("i adalah float64: %f\n", f)
	} else {
		fmt.Println("i bukan float64") // Output: i bukan float64
	}

	// Type assertion tanpa pengecekan ok (akan panic jika salah)
	// str := i.(int) // Akan menyebabkan panic
	
}
