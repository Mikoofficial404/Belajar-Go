package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	// Menyiapkan data dummy untuk dibaca
	dummyData := []byte("Baris pertama\nBaris kedua\nBaris ketiga")
	if err := os.WriteFile("data.txt", dummyData, 0644); err != nil {
		fmt.Println("Gagal membuat dummy data.txt:", err)
		return
	}

	// 1. Membaca file
	fmt.Println("--- Membaca File ---")
	readFileFully("data.txt")
	readFileLineByLine("data.txt")
	readFileByBytes("data.txt")

	// 2. Menulis file
	fmt.Println("\n--- Menulis File ---")
	writeFileFast("output.txt")
	createAndWriteFile("created.txt")
	appendToFile("log.txt")

	// 3. Proses file (fungsi yang sudah ada sebelumnya)
	fmt.Println("\n--- Proses File Existing ---")
	if err := prosesFile("data.txt"); err != nil {
		fmt.Println("Error prosesFile:", err)
	}

	// 4. Operasi Path dan File
	fmt.Println("\n--- Operasi Path dan File ---")
	fileAndPathOperations()
}

// readFileFully membaca seluruh isi file sekaligus menggunakan os.ReadFile.
// Ini adalah pengganti modern untuk ioutil.ReadFile.
func readFileFully(filename string) {
	fmt.Println("=== Metode 1: os.ReadFile (Baca Seluruh File) ===")
	content, err := os.ReadFile(filename)
	if err != nil {
		fmt.Println("Error membaca file:", err)
		return
	}
	fmt.Println(string(content))
}

// readFileLineByLine membaca file baris demi baris.
// Cocok untuk file besar agar tidak memakan banyak memori.
func readFileLineByLine(filename string) {
	fmt.Println("\n=== Metode 2: Membaca Baris per Baris (Scanner) ===")
	file, err := os.Open(filename)
	if err != nil {
		fmt.Println("Error membuka file:", err)
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	lineNum := 1
	for scanner.Scan() {
		fmt.Printf("%d: %s\n", lineNum, scanner.Text())
		lineNum++
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error saat membaca file:", err)
	}
}

// readFileByBytes membaca file dalam potongan kecil (chunk) byte.
func readFileByBytes(filename string) {
	fmt.Println("\n=== Metode 3: Baca Byte per Byte (Chunk) ===")
	file, err := os.Open(filename)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer file.Close()

	buffer := make([]byte, 10) // Buffer ukuran 10 byte
	for {
		n, err := file.Read(buffer)
		if err != nil || n == 0 {
			break
		}
		fmt.Print(string(buffer[:n]))
	}
	fmt.Println()
}

// writeFileFast menulis data ke file secara langsung.
// Jika file sudah ada, isinya akan ditimpa.
func writeFileFast(filename string) {
	fmt.Println("\n=== Metode Menulis File Cepat (os.WriteFile) ===")
	err := os.WriteFile(filename, []byte("Hallo ini file baru \n"), 0644)
	if err != nil {
		fmt.Println("Error menulis file:", err)
		return
	}
	fmt.Println("File berhasil ditulis ke", filename)
}

// createAndWriteFile menunjukkan cara membuat file dan menulis berbagai tipe data.
func createAndWriteFile(filename string) {
	fmt.Println("\n=== Metode Membuat dan Menulis (os.Create) ===")
	file, err := os.Create(filename)
	if err != nil {
		fmt.Println("Error membuat file:", err)
		return
	}
	defer file.Close()

	// Menulis string
	if _, err := file.WriteString("Baris pertama\n"); err != nil {
		fmt.Println("Error menulis:", err)
	}

	// Menulis slice byte
	data := []byte{0x48, 0x65, 0x6c, 0x6c, 0x6f, 0x0A} // "Hello\n"
	if _, err := file.Write(data); err != nil {
		fmt.Println("Error menulis byte:", err)
	}

	// Menulis dengan format (seperti Printf)
	umur := 30
	if _, err := fmt.Fprintf(file, "Umur saya: %d tahun\n", umur); err != nil {
		fmt.Println("Error formatted write:", err)
	}
	fmt.Println("File", filename, "berhasil dibuat dan ditulis")
}

// appendToFile menambahkan data ke akhir file tanpa menghapus isi sebelumnya.
func appendToFile(filename string) {
	fmt.Println("\n=== Metode Append (Menambahkan ke Akhir File) ===")
	// os.O_APPEND: Tambah di akhir, os.O_CREATE: Buat jika belum ada
	file, err := os.OpenFile(filename, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0644)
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
	fmt.Println("Data berhasil ditambahkan ke", filename)
}

// prosesFile memproses file baris demi baris dan mengembalikan error jika gagal.
func prosesFile(namaFile string) error {
	file, err := os.Open(namaFile)
	if err != nil {
		return fmt.Errorf("error membuka file: %v", err)
	}
	defer func() {
		if cerr := file.Close(); cerr != nil {
			fmt.Println("error menutup file:", cerr)
		}
	}()

	scanner := bufio.NewScanner(file)
	lineNum := 1
	for scanner.Scan() {
		fmt.Printf("%d: %s\n", lineNum, scanner.Text())
		lineNum++
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error membaca file: %v", err)
	}

	fmt.Printf("Total %d baris diproses\n", lineNum-1)
	return nil
}

// fileAndPathOperations mendemonstrasikan manipulasi path dan pengecekan file.
func fileAndPathOperations() {
	// Mendapatkan direktori kerja saat ini
	dir, err := os.Getwd()
	if err != nil {
		fmt.Println("Error mendapatkan working directory:", err)
		return
	}
	fmt.Println("Direktori kerja:", dir)

	// Menggabungkan path (Join aman untuk cross-platform)
	fileName := "file1.txt"
	filePath := filepath.Join(dir, fileName)
	fmt.Println("Full path file:", filePath)

	file2 := filepath.Join("data", "subdata", "file2.txt")
	fmt.Println("Path relatif file2:", file2)

	// Mendapatkan path absolut
	absPath, err := filepath.Abs(file2)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Path absolut file2:", absPath)

	// Memecah path menjadi direktori dan nama file
	fmt.Println("\n--- Informasi Path ---")
	dirAbs := filepath.Dir(absPath)
	fileAbs := filepath.Base(absPath)
	fmt.Println("Direktori:", dirAbs)
	fmt.Println("Nama file:", fileAbs)

	// Mendapatkan ekstensi file
	ext := filepath.Ext(fileAbs)
	fmt.Println("Ekstensi file:", ext)

	// Mengecek keberadaan file
	fmt.Println("\n--- Cek Keberadaan File ---")
	// Menggunakan variabel filePath yang sudah didefinisikan sebelumnya
	_, err = os.Stat(filePath)
	if os.IsNotExist(err) {
		fmt.Printf("File %s TIDAK ditemukan\n", fileName)
	} else if err != nil {
		fmt.Println("Error checking file:", err)
	} else {
		fmt.Printf("File %s ditemukan\n", fileName)
	}

	// Membuat direktori baru (dan parent direktori jika perlu)
	newDir := filepath.Join("data", "test")
	err = os.MkdirAll(newDir, 0755) // 0755 adalah permission (rwxr-xr-x)
	if err != nil {
		fmt.Println("Error membuat direktori:", err)
		return
	}
	fmt.Println("Direktori berhasil dibuat:", newDir)
}
