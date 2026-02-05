package exam

import "fmt"

//Buat slice dari array yang berisi angka 1-10, lalu ambil elemen ke-3 sampai ke-7
func main(){
	arr := [10]int{1,2,3,4,5,6,7,8,9,10}
	slice := arr[2:7]
	fmt.Println(slice)
}