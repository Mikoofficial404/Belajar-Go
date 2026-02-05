package exam

import "fmt"

func main() {
	angka := 50

	for i := 2; i < angka; i++ {
		isPrima := true
		for j := 2; j < i; j++ {
			if i%j == 0 {
				isPrima = false
				break
			}
		}
		if isPrima {
			fmt.Println(i)
		}
	}
}
