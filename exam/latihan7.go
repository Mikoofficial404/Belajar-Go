package exam

import "fmt"


func main(){
	siswa := map[string]int{
		"John": 80,
		"Andi": 90,
		"Budi": 95,
	}

	// Menampilkan data siswa
	for nama, nilai := range siswa {
		fmt.Println("Nama:", nama, "- Nilai:", nilai)
	}
}