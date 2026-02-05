package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// readers mendemonstrasikan pembacaan input menggunakan bufio.NewReader dan bufio.Scanner
func readers() {
	fmt.Println("\n=== Demo bufio (NewReader & Scanner) ===")
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Masukkan nama Anda: ")

	// Membaca input hingga karakter newline (\n) ditemukan
	nama, _ := reader.ReadString('\n')
	// Menghapus karakter newline (enter) di akhir string agar bersih
	nama = strings.TrimSpace(nama)
	fmt.Printf("Halo, %s!\n", nama)

	fmt.Printf("Kalimat yang dimasukkan (quoted): %q\n", nama)
	fmt.Printf("Panjang kalimat: %d karakter\n", len(nama))

	// Menggunakan bufio.Scanner untuk membaca beberapa baris input
	fmt.Print("\nMasukkan beberapa kata (tekan Enter dua kali untuk selesai):\n")
	scanner := bufio.NewScanner(os.Stdin)
	var kataKata []string

	for scanner.Scan() {
		input := scanner.Text()
		if input == "" { // Berhenti jika baris kosong (pengguna menekan Enter lagi)
			break
		}
		kataKata = append(kataKata, input)
	}

	fmt.Println("Daftar kata yang Anda masukkan:")
	for i, kata := range kataKata {
		fmt.Printf("%d. %s\n", i+1, kata)
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error saat scanning:", err)
	}
}

// scan mendemonstrasikan penggunaan fmt.Scan, fmt.Scanln, dan fmt.Scanf
func scan() {
	fmt.Println("\n=== Demo fmt.Scan (Scanln, Scanf, Scan) ===")

	// fmt.Scanln: Membaca hingga baris baru
	var nama string
	fmt.Print("Masukkan satu nama (Scanln): ")
	fmt.Scanln(&nama)
	fmt.Printf("Halo, %s!\n", nama)

	// fmt.Scanf: Membaca dengan format tertentu
	// Note: Scanf bisa tricky dengan newline yang tersisa di buffer,
	// jadi kadang perlu pembersihan buffer atau hati-hati penggunaannya.
	var umur int
	var kota string
	fmt.Print("Masukkan umur dan kota (contoh: 25 Jakarta): ")
	fmt.Scanf("%d %s", &umur, &kota)
	fmt.Printf("Umur: %d, Kota: %s\n", umur, kota)

	// fmt.Scan: Membaca input dipisahkan spasi (whitespace)
	var kata1, kata2, kata3 string
	fmt.Print("Masukkan 3 kata dipisah spasi: ")
	fmt.Scan(&kata1, &kata2, &kata3)
	fmt.Printf("Kata 1: %s, Kata 2: %s, Kata 3: %s\n", kata1, kata2, kata3)
}

func main() {
	fmt.Println("=== Output Console (Print, Println, Printf) ===")
	// fmt.Print: Menampilkan teks tanpa baris baru di akhir
	fmt.Print("Halo, ")
	fmt.Print("Dunia!\n") // Perlu \n manual jika ingin ganti baris

	// fmt.Println: Menambahkan baris baru secara otomatis di akhir
	fmt.Println("Ini baris pertama dengan Println")
	fmt.Println("Ini baris kedua dengan Println")

	// fmt.Printf: Mencetak dengan format (placeholder)
	nama := "Budi"
	umur := 25
	fmt.Printf("Nama: %s, Umur: %d\n", nama, umur)

	// Format float
	pi := 3.14159
	fmt.Printf("Nilai Pi (2 desimal) = %.2f\n", pi)

	// Memanggil fungsi demo input
	// scan()    // Uncomment jika ingin mencoba fmt.Scan (bisa konflik buffer dengan bufio)
	readers() // Menggunakan bufio yang lebih robust untuk input baris
}

/*
Contoh Output Program:

=== Output Console (Print, Println, Printf) ===
Halo, Dunia!
Ini baris pertama dengan Println
Ini baris kedua dengan Println
Nama: Budi, Umur: 25
Nilai Pi (2 desimal) = 3.14

=== Demo bufio (NewReader & Scanner) ===
Masukkan nama Anda: Budi Santoso
Halo, Budi Santoso!
Kalimat yang dimasukkan (quoted): "Budi Santoso"
Panjang kalimat: 12 karakter

Masukkan beberapa kata (tekan Enter dua kali untuk selesai):
Apel
Jeruk
Mangga

Daftar kata yang Anda masukkan:
1. Apel
2. Jeruk
3. Mangga
*/
