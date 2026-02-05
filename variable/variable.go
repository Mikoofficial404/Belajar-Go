package variable

import "fmt"

func main() {
	var nama1 string = "Budi"
	var umur1 int = 20

	var nama = "Budi" // Go otomatis tahu ini string
	var umur = 25     // Go otomatis tahu ini int

	//Short variable declaration (:=)

	nama2 := "Budi"
	// nama := "Siti"  // ERROR: no new variables on left side
	umur2 := 25

	nama2 = "Siti" // OK: ini re-assignment

	fmt.Println(nama, umur)
	fmt.Println(nama1, umur1)
	fmt.Println(nama2, umur2)
}
