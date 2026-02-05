package fungsi

import "fmt"

//Anonymous function adalah fungsi tanpa nama. Sering digunakan untuk operasi sekali pakai atau sebagai closure.

func main (){
	 // Anonymous function langsung dieksekusi
	func ()  {
		fmt.Println("Ini adalah anonymous function")
	}()

	// Anonymous function dengan parameter
	func (nama string)  {
		fmt.Printf("Halo, %s! Selamat datang di Go!\n", nama)
	}("Andi")

	 // Anonymous function disimpan dalam variabel
	 salam := func (nama string) string {
		return "Selamat pagi, " + nama + "!"
	 }

	 fmt.Println(salam("Ani"))

	   // Anonymous function dengan return value
	hasil := func(a,b int) int {
		return a + b
	}(5, 7)
	fmt.Println(hasil)
}