package fungsi

import "fmt"

//func namaFungsi(parameter1 tipe1, parameter2 tipe2) tipeReturn {
//	// body fungsi
//	return nilai
//}

// Contoh 1: Fungsi Sederhana

// Fungsi tanpa parameter dan tanpa return
func sapa() {
	fmt.Println("Hallo , Selamat Belajar Golang")
}

func main() {
	sapa() // Memanggil fungsi
}

//Contoh 2: Fungsi dengan Return

func dapatkanNama() string {
	return "Budi Santoso"
}

func main1() {
	nama := dapatkanNama()
	fmt.Println("Nama saya adalah", nama, "")
}
