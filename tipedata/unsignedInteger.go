package tipedata

import "fmt"

func main() {
	var umur uint8 = 25
	var jumlahPenduduk uint32 = 280000000
	var fileSize uint64 = 4294967296

	fmt.Println("umur", umur)
	fmt.Println("jumlahPenduduk", jumlahPenduduk)
	fmt.Println("fileSize", fileSize)

	var signed int8 = -10 // OK
	// var unsigned uint8 = -10  // ERROR: constant -10 overflows uint8
	var unsigned uint8 = 255
	fmt.Println("signed", signed)
	fmt.Println("unsigned", unsigned)
}
