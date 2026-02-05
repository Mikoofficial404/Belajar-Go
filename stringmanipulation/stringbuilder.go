package stringmanipulation

import (
	"fmt"
	"strings"
)

//String Builder untuk Performa Tinggi

// Untuk operasi penggabungan string yang berulang (dalam loop), gunakan strings.Builder
// untuk efisiensi memori.

// Mengapa strings.Builder lebih efisien?
// Menghindari pembuatan objek string baru反复 saat penggabungan.

// Contoh Penggunaan:

func concatWithBuilder(words []string) string {
	var builder strings.Builder
	for _, word := range words {
		builder.WriteString(word)
		builder.WriteString(" ")
	}
	return strings.TrimSpace(builder.String())
}

func main() {
	words := []string{"Go", "adalah", "bahasa", "pemrograman", "modern"}
	result := concatWithBuilder(words)
	fmt.Println(result) // Output: Go adalah bahasa pemrograman modern
}

//Perbandingan Performa:

// + operator: Lambat untuk penggabungan beruntun
// fmt.Sprintf(): Cukup efisien tapi tetap alokasi memori baru
// strings.Builder: Paling efisien untuk operasi berulang
