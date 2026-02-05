package stringmanipulation

import (
	"fmt"
	"strings"
)

func main() {
	text := "  hello world "
	// 1. Menghitung panjang
	fmt.Println(len(text)) // 15 (termasuk spasi)

	// 2. Mengubah huruf besar/kecil
	fmt.Println(strings.ToUpper(text)) // "  HELLO WORLD  "
	fmt.Println(strings.ToLower(text)) // "  hello world  "

	// 3. Trim (menghapus karakter di awal/akhir)
	fmt.Println(strings.TrimSpace(text)) // "hello world"

	// 4. Mengganti substring
	fmt.Println(strings.Replace(text, "world", "Golang", 1)) // "  hello Golang  "

	// 5. Pemisahan string
	words := strings.Split("apel,jeruk,mangga", ",")
	fmt.Println(words) // [apel jeruk mangga]

	// 6. Pengecekan substring
	fmt.Println(strings.Contains("hello world", "world")) // true
	fmt.Println(strings.HasPrefix("hello", "he"))         // true
	fmt.Println(strings.HasSuffix("hello.go", ".go"))     // true

	// 7. Pencarian index
	fmt.Println(strings.Index("hello", "ll"))           // 2 (posisi substring)
	fmt.Println(strings.LastIndex("hello hello", "ll")) // 7 (kemunculan terakhir
}
