//Defer Statement
// defer digunakan untuk menunda eksekusi fungsi hingga fungsi yang mengandungnya selesai.
// Sangat berguna untuk cleanup operations.

// Karakteristik Defer:
// Eksekusi ditunda hingga fungsi selesai
// Multiple defer dieksekusi dalam urutan LIFO (Last In First Out)
// Argument defer dievaluasi saat defer dipanggil

package fungsi

import "fmt"

func contohDefer() {
	defer fmt.Println("1. Ini dieksekusi terakhir")
    fmt.Println("2. Ini dieksekusi pertama")
    fmt.Println("3. Ini dieksekusi kedua")
}

// Multiple defer - LIFO

func contohDefer2(){
	defer fmt.Println("Defer 1")
    defer fmt.Println("Defer 2")
    defer fmt.Println("Defer 3")
    fmt.Println("Function body")
}

// Defer dengan parameter
func contohDefer3(){
	angka := 10
	defer fmt.Println("Nilai angka saat defer dipanggil:", angka)

	angka = 20
	fmt.Println("Nilai angka di dalam fungsi:", angka)
}

// Defer untuk cleanup
func bacaFile(namaFile string){
	fmt.Println("Membuka file:", namaFile)
    defer fmt.Println("Menutup file:", namaFile)
    
    fmt.Println("Membaca file...")
    fmt.Println("Memproses data...")
    // File akan ditutup otomatis meskipun ada error
}
// Defer dengan anonymous function
func contohDefer4(){
	x:= 5
	defer func(){
		 fmt.Println("Nilai x dalam defer:", x)
	}()

	x = 10
	fmt.Println("Nilai x sekarang:", x)
}
// Defer untuk tracking execution time
func operasiBerat() {
    defer func() {
        fmt.Println("Operasi selesai!")
    }()
    
    fmt.Println("Memulai operasi...")
    // Simulasi operasi
    sum := 0
    for i := 0; i < 1000; i++ {
        sum += i
    }
    fmt.Println("Hasil:", sum)
}


func main() {
    fmt.Println("=== Contoh 1 ===")
    contohDefer()
    
    fmt.Println("\n=== Contoh 2: Multiple Defer ===")
    contohDefer2()
    
    fmt.Println("\n=== Contoh 3: Defer dengan Parameter ===")
    contohDefer3()
    
    fmt.Println("\n=== Contoh 4: Cleanup ===")
    bacaFile("data.txt")
    
    fmt.Println("\n=== Contoh 5: Defer dengan Closure ===")
    contohDefer4()
    
    fmt.Println("\n=== Contoh 6: Tracking Execution ===")
    operasiBerat()
}

// Use Cases Defer:
// ✅ Menutup file atau koneksi database
// ✅ Unlock mutex
// ✅ Logging dan monitoring
// ✅ Recovery dari panic
// ✅ Cleanup resources