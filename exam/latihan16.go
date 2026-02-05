package exam

import (
	"fmt"
	"strings"
)

func jumlahKata(text string) int {
	kata := strings.Fields(text)
	return len(kata)
}

func isPalindrome(text string) bool {
	text = strings.ToLower(text)

	text = strings.ReplaceAll(text, " ", "")

	// 3. Balik string pakai rune
	runes := []rune(text)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}

	// 4. Bandingkan
	return text == string(runes)

}

func main() {
	//Balik String
	text := "Halo!"
	runes := []rune(text)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	fmt.Println(string(runes))

	//Jumlah Kata
	fmt.Println(jumlahKata(text))

	fmt.Println(isPalindrome("katak"))           // true
	fmt.Println(isPalindrome("makan"))           // false
	fmt.Println(isPalindrome("Kasur ini rusak")) // true
}
