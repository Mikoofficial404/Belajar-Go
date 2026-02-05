package exam

import "fmt"

func main() {
	tinggi := 9
	tengah := 5
	for i := 1; i <= tinggi; i++ {
		if i <= tengah {
			spasi := tengah - i
			bintang := 2*i - 1
			for j := 1; j <= spasi; j++ {
				fmt.Printf(" ")
			}
			for j := 1; j <= bintang; j++ {
				fmt.Printf("*")
			}
			fmt.Println()
		}
		if i > tengah {
			spasi := i - tengah
			bintang := 2*(tinggi-i) + 1
			for j := 1; j <= spasi; j++ {
				fmt.Printf(" ")
			}
			for j := 1; j <= bintang; j++ {
				fmt.Printf("*")
			}
			fmt.Println()
		}
	}
}
