package perulangan

import "fmt"

func main() {
	for i := 0; i < 10; i++ {
		fmt.Println("angka", i)
	}

	fmt.Println("Countdown dimulai...")
	for j := 10; j >= 0; j-- {
		fmt.Println("angka", j)
	}

	fmt.Println("Start!")
}
