package fungsi

import "fmt"

//Parameter vs Argument:
//
//    Parameter: Variabel yang didefinisikan dalam deklarasi fungsi
//    Argument: Nilai aktual yang dikirim ke fungsi saat dipanggil
//
//Contoh 3: Fungsi dengan Parameter

func sapaNama(nama string) {
	fmt.Println("Halo, Nama saya", nama)
}

// Fungsi dengan multiple parameter
func tambah(a int, b int) int {
	return a + b
}

// Parameter dengan tipe yang sama bisa disingkat
func kali(a, b, c int) int {
	return a * b * c
}

func main() {
	sapaNama("Budi") // // Output: Halo, Budi (ini argument)

	hasil := tambah(10, 20)
	fmt.Println("Hasil dari 10 + 20 =", hasil)

	hasil2 := kali(10, 20, 30)
	fmt.Println("Hasil dari 10 * 20 * 30 =", hasil2)
}
