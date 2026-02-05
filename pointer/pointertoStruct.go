package pointer

import "fmt"

type Person struct {
	Name string
	Age int
}

func main(){
	p1 := Person {"Alice", 30}

	//Pointer ke struct
	ptr := &p1

	//Akses field (2 cara):
	fmt.Println((*ptr).Name) // Manual dereference
	fmt.Println(ptr.Name)

	// Ubah field melalui pointer
    ptr.Age = 31
    fmt.Println(p1) // {Alice 31}
}