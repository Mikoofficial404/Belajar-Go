package percabangan

import "fmt"

func main() {

	// ===============================
	// Switch dasar: nama hari
	// ===============================
	hari := 3

	switch hari {
	case 1:
		fmt.Println("Senin")
	case 2:
		fmt.Println("Selasa")
	case 3:
		fmt.Println("Rabu")
	case 4:
		fmt.Println("Kamis")
	case 5:
		fmt.Println("Jumat")
	case 6:
		fmt.Println("Sabtu")
	case 7:
		fmt.Println("Minggu")
	default:
		fmt.Println("Hari tidak valid")
	}

	// ===============================
	// Multiple values dalam satu case
	// ===============================
	switch hari {
	case 1, 2, 3, 4, 5:
		fmt.Println("Hari Kerja")
	case 6, 7:
		fmt.Println("Akhir Pekan")
	default:
		fmt.Println("Hari tidak valid")
	}

	// ===============================
	// Switch tanpa ekspresi (nilai)
	// ===============================
	nilai := 75

	switch {
	case nilai >= 90:
		fmt.Println("Grade: A")
	case nilai >= 80:
		fmt.Println("Grade: B")
	case nilai >= 70:
		fmt.Println("Grade: C")
	case nilai >= 60:
		fmt.Println("Grade: D")
	default:
		fmt.Println("Grade: E")
	}

	// ===============================
	// Switch dengan kondisi kompleks
	// ===============================
	umur := 25
	status := "menikah"

	switch {
	case umur < 17:
		fmt.Println("Masih di bawah umur")
	case umur >= 17 && umur < 25:
		fmt.Println("Dewasa muda")
	case umur >= 25 && status == "menikah":
		fmt.Println("Dewasa dan sudah berkeluarga")
	case umur >= 25 && status == "lajang":
		fmt.Println("Dewasa dan masih lajang")
	default:
		fmt.Println("Status tidak diketahui")
	}

	// ===============================
	// Contoh fallthrough
	// ===============================
	angka := 1

	switch angka {
	case 1:
		fmt.Println("Satu")
		fallthrough
	case 2:
		fmt.Println("Dua")
		fallthrough
	case 3:
		fmt.Println("Tiga")
	default:
		fmt.Println("Lebih dari tiga")
	}

	/*
		Output:
		Satu
		Dua
		Tiga

		Catatan:
		- fallthrough mengeksekusi case di bawahnya tanpa cek kondisi
		- hanya berlaku untuk satu case setelahnya
		- gunakan dengan hati-hati
	*/
}
