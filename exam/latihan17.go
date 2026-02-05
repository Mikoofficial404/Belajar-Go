package exam

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

func main() {
	fmt.Println("Hallo Welcome")
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Masukan Nama : ")
	nama, _ := reader.ReadString('\n')
	nama = strings.TrimSpace(nama)
	fmt.Printf("Halo %s \n", nama)

	if err := os.WriteFile("user.txt", []byte(nama), 0644); err != nil {
		fmt.Println("Error menulis file:", err)
		return
	}

	createLog("app.log")
	for {
		fmt.Println("\n--- File Manager Sederhana ---")
		fmt.Println("1. Baca File")
		fmt.Println("2. Tulis File (Overwrite)")
		fmt.Println("3. Tambah File (Append)")
		fmt.Println("4. Keluar")
		fmt.Print("Pilih menu: ")
		menu, _ := reader.ReadString('\n')
		menu = strings.TrimSpace(menu)
		switch menu {
		case "1":
			fmt.Print("Masukkan nama file yang ingin dibaca: ")
			namaFile, _ := reader.ReadString('\n')
			namaFile = strings.TrimSpace(namaFile)
			readFile(namaFile)
		case "2":
			fmt.Print("Masukkan nama file yang ingin ditulis: ")
			namaFile, _ := reader.ReadString('\n')
			namaFile = strings.TrimSpace(namaFile)
			writeFile(namaFile)
		case "3":
			fmt.Print("Masukkan nama file yang ingin ditambahkan: ")
			namaFile, _ := reader.ReadString('\n')
			namaFile = strings.TrimSpace(namaFile)
			appendToFile(namaFile)
		case "4":
			return
		default:
			fmt.Println("Menu tidak valid!")
		}
	}
}

func readFile(fileName string) {
	// Buka file manual supaya bisa pakai defer Close() (sesuai soal)
	f, err := os.Open(fileName)
	if err != nil {
		fmt.Println("Error membaca file:", err)
		return
	}
	defer f.Close()

	// Baca seluruh isi
	b, err := io.ReadAll(f)
	if err != nil {
		fmt.Println("Error membaca isi file:", err)
		return
	}
	text := string(b)

	// Print isi
	fmt.Println("\n--- Isi File ---")
	fmt.Println(text)

	// Hitung kata
	kata := len(strings.Fields(text))

	// Hitung baris (scanner dari string)
	scanner := bufio.NewScanner(strings.NewReader(text))
	baris := 0
	for scanner.Scan() {
		baris++
	}

	// Hitung karakter (Unicode)
	karakter := len([]rune(text))

	fmt.Printf("Jumlah Baris    : %d\n", baris)
	fmt.Printf("Jumlah Kata     : %d\n", kata)
	fmt.Printf("Jumlah Karakter : %d\n", karakter)
}

func writeFile(fileName string) {
	content, err := os.OpenFile(fileName, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		fmt.Println("Error membuka file:", err)
		return
	}
	defer content.Close()
	if _, err := content.WriteString("Hallo ini file baru \n"); err != nil {
		fmt.Println("Error menulis file:", err)
		return
	}
	fmt.Println("File berhasil ditulis ke", fileName)
}

func appendToFile(fileName string) {
	file, err := os.OpenFile(fileName, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0644)
	if err != nil {
		fmt.Println("Error membuka file:", err)
		return
	}
	defer file.Close()
	data := "Log entry baru \n"
	if _, err := file.WriteString(data); err != nil {
		fmt.Println("Error menulis ke file:", err)
		return
	}
	fmt.Println("Data berhasil ditambahkan ke", fileName)
}

func createLog(fileName string) {
	file, err := os.OpenFile(fileName, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0644)
	if err != nil {
		fmt.Println("Error membuka file:", err)
		return
	}
	defer file.Close()

	logs := []string{
		"Aplikasi dimulai",
		"Membaca file",
		"Menulis file",
		"Memproses data",
		"Aplikasi selesai",
	}

	for _, log := range logs {
		timestamp := time.Now().Format("2006-01-02 15:04:05")
		logEntry := fmt.Sprintf("%s - %s\n", timestamp, log)
		if _, err := file.WriteString(logEntry); err != nil {
			fmt.Println("Error menulis ke file:", err)
			return
		}

	}
	fmt.Println("Log berhasil ditulis ke app.log")
}
