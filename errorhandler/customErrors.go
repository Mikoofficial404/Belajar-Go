package errorhandler

import "fmt"

//Custom Errors
// Membuat Error Khusus:
// Gunakan errors.New() atau implementasikan interface error pada struct.

// Contoh dengan Struct:

type KesalahanMatematika struct {
	Pesan string
	Kode int
}

func (k KesalahanMatematika) Error() string{
	return fmt.Sprintf("Kode %d: %s", k.Kode, k.Pesan)
}


func hitung(a,b int) (int , error){
	if a < 0 || b < 0 {
		return 0, KesalahanMatematika{
			Pesan: "Bilang negatif tidak di izinkan",
			Kode: 400,
		}
	}
	return a + b, nil
}
//Penjelasan:
// Struct KesalahanMatematika mengimplementasikan method Error(),
//  sehingga bisa digunakan sebagai tipe error.

