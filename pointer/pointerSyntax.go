package pointer

import "fmt"

func main (){
	//Operator & (Address-of)
	// Mengambil alamat memori dari variabel:
	x := 10 
	p := &x // Ambil alamat x, simpan di p
	fmt.Println("Alamat x:", p) // 0xc00001a0f8
	fmt.Println("Nilai x:", x)  // 10

	//Operator * (Dereference)
	// Mengakses nilai di alamat memori yang ditunjuk pointer:
	fmt.Println("Nilai di alamat p:", *p) // 10
	*p = 20 // Ubah nilai di alamat p

	fmt.Println("Nilai x sekarang:", x) // 20
}