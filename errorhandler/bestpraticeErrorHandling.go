package errorhandler

import (
	"fmt"
	"log"
	"os"
)


func main(){
	// BENAR
	_, err := os.Open("file.txt")
	if err != nil {
		log.Fatal(err)
	}

	// SALAH (error diabaikan)
_, _ = os.Open("file.txt")


//Berikan konteks error:
// Gunakan fmt.Errorf() untuk menambah informasi:
	data, err := os.ReadFile("data.txt")
	if err != nil {
		return fmt.Errorf("gagal membuat file : %w", err)
	}

	//Hindari panic:
	// Gunakan panic hanya untuk kondisi yang tidak mungkin dipulihkan (misal: inisialisasi gagal).
	// Custom error untuk kasus spesifik:
	// Buat tipe error baru jika perlu penanganan berbeda.

	//Custom error untuk kasus spesifik:
// Buat tipe error baru jika perlu penanganan berbeda.
}