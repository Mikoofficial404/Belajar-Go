package errorhandler

import (
	"errors"
	"fmt"
)

//Error Type
//Konsep Dasar:
//Di Go, error adalah tipe data bawaan (interface) yang merepresentasikan kondisi kesalahan.
//
//Deklarasi Error:

//Deklarasi Error:

type error interface {
	Error() string
}

// Cara Kerja:
// Fungsi yang mungkin gagal mengembalikan error sebagai nilai terakhir.
// Jika tidak error, nilai nil dikembalikan.
func main() {
	result, err := pembagian(10, 0)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(result)
}

func pembagian(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("Division by zero")
	}
	return a / b, nil
}
