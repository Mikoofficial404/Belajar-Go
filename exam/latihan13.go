package exam

import (
	"fmt"
	"strings"
)

// Latihan 3:
// Buat fungsi ProcessData(data interface{}) yang menggunakan type switch untuk menangani berbagai tipe data:

//     Jika int: kalikan dengan 2
//     Jika string: balik string
//     Jika []string: gabungkan semua elemen dengan koma
//     Jika tipe lain: kembalikan "Tipe tidak didukung"

func ProcessData(data interface{}) interface{} {
	switch d := data.(type) {
	case int:
		fmt.Println(d * 2)
		return d * 2
	case string:
		runes := []rune(d)
		for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
			runes[i], runes[j] = runes[j], runes[i]
		}
		return string(runes)
	case []string:
		return strings.Join(d, ", ")
	default:
		return "Tipe tidak didukung"
	}
}

func main() {
	fmt.Println(ProcessData(5))                       // 10
	fmt.Println(ProcessData("Hello"))                 // olleH
	fmt.Println(ProcessData([]string{"a", "b", "c"})) // a,b,c
	fmt.Println(ProcessData(3.14))                    // Tipe tidak didukung
}
