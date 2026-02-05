package tipedata

import "fmt"

func main() {
	var nama string = "Budi"
	sapaan := "Selamat pagi"
	fmt.Println("nama", nama, "sapaan", sapaan)

	//String Multiline:
	pesan := `Ini adalah string
			  yang terdiri dari
			  beberapa baris`
	fmt.Println(pesan)
	//String Concatenation:

	namaDepan := "Budi"
	namaBelakang := "Setiawan"

	namaLengkap := namaDepan + " " + namaBelakang
	fmt.Println(namaLengkap)

	teks := "Hallo Go"
	panjang := len(teks)
	fmt.Println(panjang)
	//Akses Karakter dalam String:
	fmt.Println("Karakter pertama:", teks[0])
	fmt.Println("Karakter pertama: %c\n", teks[0])

	//akses karakter terakhir:
	fmt.Println("Karakter terakhir: %c\n", teks[len(teks)-1])

	// nama[0] = 'S'  // ERROR: cannot assign to nama[0]

	// Untuk mengubah, harus buat string baru
	namaLain := "S" + nama[1:]
	fmt.Println(namaLain)
}
