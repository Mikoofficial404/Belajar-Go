package exam

import "fmt"

func exam() {

	nilai := 100

	if nilai >= 100 && nilai <= 100 {
		fmt.Println("A")
	} else if nilai >= 80 && nilai <= 89 {
		fmt.Println("B")
	} else if nilai >= 70 && nilai <= 79 {
		fmt.Println("C")
	} else if nilai >= 60 && nilai <= 69 {
		fmt.Println("D")
	} else {
		fmt.Println("E")
	}
}
