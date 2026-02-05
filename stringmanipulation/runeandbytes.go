package stringmanipulation

import "fmt"

func main() {
	// Konversi string ke rune (menangani multi-byte character)
	text := "hello 世界" // "世界" = 2 karakter Unicode (6 byte)
	runes := []rune(text)
	fmt.Println(len(runes)) // 7 (5 karakter Latin + 2 karakter China)

	// Iterasi string sebagai rune
	for index, r := range text {
		fmt.Printf("%d: %c (Unicode: %U)\n", index, r, r)
	}

	// Output:
	// 0: h (Unicode: U+0068)
	// 1: e (Unicode: U+0065)
	// ...
	// 6: 界 (Unicode: U+754C)

	// Konversi rune ke string
	str := string(runes)
	fmt.Println(str) // "hello 世界"

}
