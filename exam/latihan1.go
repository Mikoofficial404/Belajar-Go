package exam

import "fmt"

func main() {
	counter := 1
	for counter <= 100 {
		if counter%3 == 0 {
			fmt.Println("Fizz")
		} else if counter%5 == 0 {
			fmt.Println("Buzz")
		} else if counter%3 == 0 && counter%5 == 0 {
			fmt.Println("FizzBuzz")
		} else {
			fmt.Println(counter)
		}
		counter++
	}
}
