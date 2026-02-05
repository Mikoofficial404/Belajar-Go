package perulangan

import "fmt"

func main() {
	for i := 0; i <= 3; i++ {
		for j := 0; j <= 3; j++ {
			fmt.Printf("i=%d, j=%d\n", i, j)
		}
		fmt.Println("----")
	}

	//i=1, j=1
	//i=1, j=2
	//i=1, j=3
	//---
	//i=2, j=1
	//i=2, j=2
	//i=2, j=3
	//---
	//i=3, j=1
	//i=3, j=2
	//i=3, j=3
	//---

	//Membuat segitiga bintang

	for i := 1; i <= 5; i++ {
		for j := 1; j <= i; j++ {
			fmt.Printf("*")
		}
		fmt.Println()
	}
	//indeks i1 ini j*
	//indeks i2 ini j*  ini j*
	//indeks i3 ini j*  ini j*  ini j*
	//indeks i4 ini j*  ini j*  ini j*  ini j*
	//indeks i5 ini j*  ini j*  ini j*  ini j*  ini j*

	fmt.Println("Tabel Perkalian 1-5:")
	fmt.Println("-------------------")

	for i := 1; i <= 5; i++ {
		for j := 1; j <= 5; j++ {
			fmt.Printf("%d x %d = %d\t", i, j, i*j)
		}
		fmt.Println()
	}

OuterLoop:
	for i := 1; i <= 3; i++ {
		for j := 1; j <= 3; j++ {
			if i == 2 && j == 2 {
				break OuterLoop // Break loop luar
			}
			fmt.Printf("i=%d, j=%d\n", i, j)
		}
	}
	fmt.Println("Program selesai")
}
