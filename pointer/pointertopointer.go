package pointer

import "fmt"

func main(){
	x := 10
	p := &x // p menunjuk ke x
	pp := &p // pp menunjuk ke p

	 fmt.Println("Nilai x:", x)         // 10
    fmt.Println("Nilai *p:", *p)       // 10
    fmt.Println("Nilai **pp:", **pp)   // 10

	**pp = 50 // Ubah nilai x melalui pp
    fmt.Println("x setelah diubah:", x) // 50

}