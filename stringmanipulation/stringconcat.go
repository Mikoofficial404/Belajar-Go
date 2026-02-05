package stringmanipulation

import (
	"fmt"
	"strings"
)

func main() {
	firstName := "John"
	lastName := "Doe"
	age := 30
	fullName := firstName + " " + lastName
	parts := []string{"Apple", "Orange", "Banana"}
	result := strings.Join(parts, ", ")
	info := fmt.Sprintf("Nama: %s, Umur: %d", fullName, age)
	fmt.Println(info)
	fmt.Println(result)

}
