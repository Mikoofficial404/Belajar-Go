package fungsi

import "fmt"

// Fungsi biasa
func tambah(a, b int) int {
    return a + b
}


func kurang (a,b int) int {
	return a - b
}

// Fungsi yang menerima fungsi sebagai parameter

func operasi (a, b int , op func (int, int) int) int {
	return op(a,b)
}

// Fungsi yang mengembalikan fungsi
func dapatkanOperasi (operator string) func (int, int) int {
	switch operator {
	case "+":
		return tambah
	case "-":
		return kurang
	default:
		return func(a, b int) int { return 0}	
	}
}

func main(){
	 // Menyimpan fungsi dalam variabel
    var fungsiMatematika func(int, int) int
    fungsiMatematika = tambah
	fmt.Println("10 + 5 =", fungsiMatematika(10,5))

	 // Mengirim fungsi sebagai parameter
	 hasil := operasi(10, 5 , tambah)
	 hasil2 := operasi(10, 5, kurang)
	 fmt.Println("Hasil operasi:", hasil)
	 fmt.Println("Hasil operasi:", hasil2)

	 // Mendapatkan fungsi dari fungsi lain
	 op := dapatkanOperasi("+")
	 fmt.Println("Hasil dari dapatkanOperasi:", op(20,10))
	 
	 op2 := dapatkanOperasi("-")
	 fmt.Println("Hasil dari dapatkanOperasi:", op2(20,10))
}

