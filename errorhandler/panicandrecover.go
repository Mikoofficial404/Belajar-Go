package errorhandler

import "fmt"

//Panic dan Recover

// Panic:

//     Menyebabkan program crash kecuali ada recover.
//     Digunakan untuk kesalahan fatal (misal: logika program rusak).

func init(){
	panic("Data Awal Tidak Valid") // Program akan berhenti
}

//Recover:

    // Menangkap panic untuk mencegah crash.
    // Hanya efektif jika dipanggil dalam fungsi defer.

func amankanOperasi(){
	defer func ()  {
		if r := recover(); r != nil {
			fmt.Println("Tertangkap panic:", r)
		}
	}()

	// Kode berpotensi panic
    panic("Terjadi masalah!")
}

//Catatan:
// panic dan recover sebaiknya diinterpretasikan sebagai mekanisme darurat,
//  bukan pengganti error handling biasa.