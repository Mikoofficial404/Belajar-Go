package tipedata

import "fmt"

func main() {
	//Rune adalah alias untuk int32 yang merepresentasikan Unicode code point.Digunakan untuk karakter Unicode.
	var huruf rune = 'A'
	var emoji = '😊'
	fmt.Println("Huruf: %c (nilai: %d)\n", huruf, huruf)
	fmt.Println("Emoji: %c (nilai: %d)\n", emoji, emoji)

	teks := "Hello World!"
	runes := []rune(teks)
	fmt.Println("Panjang string (bytes)", len(runes)) //Panjang string (bytes): 5

}
