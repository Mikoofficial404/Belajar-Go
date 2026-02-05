package methodsandinterface

import "fmt"

//Type Switch
//
//Type switch adalah konstruksi yang memungkinkan kita untuk melakukan tindakan berbeda berdasarkan tipe data dari nilai interface.
//Ditulis dengan kata kunci switch dan mengikuti sintaks value.(type).
//
//Contoh type switch:

func whatType(i interface{}) {
	switch t := i.(type) {
	case int:
		fmt.Printf("Tipe: int, Nilai: %d\n", t)
	case string:
		fmt.Printf("Tipe: string, Nilai: %s\n", t)
	case bool:
		fmt.Printf("Tipe: bool, Nilai: %t\n", t)
	case []int:
		fmt.Printf("Tipe: []int, Nilai: %v\n", t)
	default:
		fmt.Printf("Tipe tidak dikenal: %T, Nilai: %v\n", t, t)
	}
}

func main() {
	whatType(42)
	whatType("hello")
	whatType(true)
	whatType([]int{1, 2, 3})
	whatType(3.14)
}

//Tipe: int, Nilai: 42
//Tipe: string, Nilai: hello
//Tipe: bool, Nilai: true
//Tipe: []int, Nilai: [1 2 3]
//Tipe tidak dikenal: float64, Nilai: 3.14
