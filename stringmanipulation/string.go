package stringmanipulation

import "fmt"

func main() {
	// Deklarasi dengan kutip ganda (escape sequence dikenali)
	str := "Hello, World!\n"
	// Deklarasi dengan backtick (raw string, escape sequence diabaikan)
	str2 := `Baris pertama\nBaris kedua`
	fmt.Println(str)
	fmt.Println(str2)

}
