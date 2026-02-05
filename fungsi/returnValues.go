package fungsi

import "fmt"

func luasPersegiPanjang(panjang, lebar float64) float64 {
	return panjang * lebar
}

func main() {
	luas := luasPersegiPanjang(10.5, 5.2)
	fmt.Printf("Luas: %.2f\n", luas) // Output: Luas: 54.60
}
