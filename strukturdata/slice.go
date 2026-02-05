package strukturdata

import "fmt"

/*
Slice di Go:

Slice adalah struktur data yang:
1. Fleksibel → ukurannya bisa berubah (pakai append)
2. Merujuk ke array di belakang layar
3. Lebih sering dipakai dibanding array karena lebih praktis

Slice TIDAK menyimpan data sendiri,
tetapi menyimpan:
- pointer ke array
- length (panjang)
- capacity (kapasitas)
*/

func main() {
	// Deklarasi & inisialisasi slice
	// Ini adalah slice, bukan array
	colors := []string{"red", "green", "blue"}
	fmt.Println("Colors:", colors)

	// Array memiliki ukuran tetap
	arr := [5]int{1, 2, 3, 4, 5}

	// Slice adalah referensi ke sebagian array
	// arr[1:4] berarti:
	// mulai dari index 1 sampai sebelum index 4
	slice := arr[1:4]

	fmt.Println("Slice:", slice)

	// len → jumlah elemen di slice
	fmt.Println("Length slice:", len(slice)) // 3

	// cap → kapasitas dari index awal slice
	// sampai akhir array aslinya
	fmt.Println("Capacity slice:", cap(slice)) // 4

	// append menambah elemen ke slice
	// jika capacity cukup → pakai array lama
	// jika tidak → Go membuat array baru
	slice = append(slice, 5, 6)
	fmt.Println("Slice setelah append:", slice)

	// copy digunakan untuk menduplikasi slice
	// agar tidak mereferensi data yang sama
	newSlice := make([]int, len(slice))
	copy(newSlice, slice)
	fmt.Println("New slice (hasil copy):", newSlice)

	// make digunakan untuk membuat slice
	// make([]tipe, length, capacity)
	numbers := make([]int, 3, 5)
	fmt.Println("Numbers:", numbers)
	fmt.Println("Length numbers:", len(numbers))
	fmt.Println("Capacity numbers:", cap(numbers))
}
