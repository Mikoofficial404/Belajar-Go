package exam

import "fmt"

func swap(a, b *int) {
	temp := *a
	*a = *b
	*b = temp
}

type Product struct {
    Name  string
    Price float64
}

func changePrice(p *Product, newPrice float64) {
	p.Price = newPrice
}

func double(pp **int) {
	**pp = **pp * 2
}


func main(){
	products := Product{"Apple", 1000}

	
	fmt.Println("Harga Saat ini", products.Price)
	changePrice(&products, 2.0000)
	fmt.Printf("Harga Berubah: %.2f\n", products.Price)
}