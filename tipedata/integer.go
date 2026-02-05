package tipedata

import "fmt"

//Tipe
//
//Ukuran
//
//Range
//
//int8
//
//8-bit
//
//-128 hingga 127
//
//int16
//
//16-bit
//
//-32,768 hingga 32,767
//
//int32
//
//32-bit
//
//-2,147,483,648 hingga 2,147,483,647
//
//int64
//
//64-bit
//
//-9,223,372,036,854,775,808 hingga 9,223,372,036,854,775,807
//
//int
//
//32 atau 64-bit
//
//Tergantung arsitektur sistem

func main() {
	var umur int8 = 25
	var populasi int32 = 1000000
	var jarak int64 = 9876543210
	var skor int = 100

	a := 10
	b := 3

	fmt.Println("Umur:", umur)
	fmt.Println("Populasi:", populasi)
	fmt.Println("Jarak:", jarak)
	fmt.Println("Skor:", skor)

	fmt.Println("Penjumlahan:", a+b) // 13
	fmt.Println("Pengurangan:", a-b) // 7
	fmt.Println("Perkalian:", a*b)   // 30
	fmt.Println("Pembagian:", a/b)   // 3 (integer division)
	fmt.Println("Modulus:", a%b)     // 1
}
