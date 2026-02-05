package strukturdata

import "fmt"

/*
Map di Go:

Map adalah struktur data key–value.

Ciri-ciri utama Map:
1. Key harus unik → jika key sama, value akan ditimpa
2. Akses data sangat cepat karena menggunakan hash table
3. Tidak memiliki urutan (unordered)
   → urutan data saat di-print bisa berubah-ubah

Bentuk umum map:
map[keyType]valueType
Contoh:
map[string]int
*/

func main() {
	// Map literal (deklarasi + inisialisasi)
	ages := map[string]int{
		"John":  30,
		"Alice": 25,
	}
	fmt.Println("Ages:", ages)

	// Membuat map kosong menggunakan make
	scores := make(map[string]int)

	// Menambahkan / mengupdate data ke map
	scores["Bob"] = 85
	fmt.Println("Scores:", scores)

	// Mengakses nilai dari map
	score := scores["Bob"]
	fmt.Println("Score Bob:", score)

	// Mengecek apakah key ada di map
	value, exists := scores["Bob"]
	if exists {
		fmt.Println("Bob exists, score:", value)
	} else {
		fmt.Println("Bob tidak ditemukan")
	}

	// Menghapus data dari map
	delete(scores, "Bob")
	fmt.Println("Scores setelah delete:", scores)
}
