package pointer

import "fmt"

func ubahNilai(p *int){
	*p = 100 // Ubah nilai di alamat yang ditunjuk p
}

// Pass by value (tidak mengubah asli)
func ubahValue(a int) { a = 100 }

// Pass by reference (mengubah asli)
func ubahReference(a *int) { *a = 100 }

func main(){
	x := 10
	fmt.Println("Sebelum ", x) // 10

	ubahNilai(&x) // Kirim alamat x
	fmt.Println("Sesudah", x) // 100
}