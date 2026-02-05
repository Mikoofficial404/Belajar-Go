package errorhandler

import "fmt"

//Error Handling Pattern
//Cara Standar:
//Gunakan if err != nil setelah pemanggilan fungsi yang mengembalikan error.
//
//Contoh Terstruktur:

func prosesData() {
	data, err := bacaFile("data.txt")
	if err != nil {
		fmt.Println("Error Baca File:", err)
		return
	}

	//Langka 2
	hasil, err := olahData(data)
	if err != nil {
		fmt.Println("Error Olah Data:", err)
		return
	}

	fmt.Println("Hasil:", hasil)
}
