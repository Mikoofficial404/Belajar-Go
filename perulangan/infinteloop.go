package perulangan

import "fmt"

func main() {
	counter := 1

	for {
		fmt.Println("Look ke-", counter)
		if counter == 5 {
			break
		}
		counter++
	}
	fmt.Println("Loop selesai")
}
