package perulangan

import "fmt"

func main() {
	for i := 0; i < 10; i++ {
		if i == 6 {
			break // Stop loop saat i = 6
		}
		fmt.Println(i)
	}
	fmt.Println("Loop selesai")

	for i := 0; i < 10; i++ {
		if i%2 == 0 {
			continue // Lewati angka genap
		}
		fmt.Println(i)
	}
	angka := []int{1, 2, 3, -4, 5, -6, 7, 8, -9, 10}
	fmt.Println("Angka positif")
	for _, num := range angka {
		if num < 0 {
			continue // Lewati angka negatif
		}
		if num > 7 {
			break // Stop jika angka > 7
		}
		fmt.Println(num)
	}
}
