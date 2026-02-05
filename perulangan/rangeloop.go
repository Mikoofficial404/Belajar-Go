package perulangan

import "fmt"

func main() {
	//Range digunakan untuk iterasi pada array, slice, map, atau string.
	buah := []string{"apel", "jeruk", "anggur"}

	for index, value := range buah {
		fmt.Println("Index %d: %s\n", index, value)
	}

	// Mengabaikan index dengan _
	for _, value := range buah {
		fmt.Println("Buah:", value)
	}

	kata := "Golang"
	for index, huruf := range kata {
		fmt.Printf("Kata ke-%d: %c\n", index, huruf)
	}

	siswa := map[string]int{
		"Andi": 10,
		"Budi": 12,
		"Cici": 14,
	}

	for nama, nilai := range siswa {
		fmt.Println("%s: %d\n", nama, nilai)
	}
}
