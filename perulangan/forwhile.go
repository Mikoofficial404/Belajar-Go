package perulangan

import "fmt"

func main() {
	//For loop tanpa inisialisasi dan post statement, mirip dengan while di bahasa lain.
	counter := 1

	for counter <= 10 {
		fmt.Println(counter)
		counter++
	}

	var password string
	attempts := 0
	maxAttempts := 3

	for attempts < maxAttempts {
		fmt.Println("Masukkan password:")
		fmt.Scanln(&password)
		if password == "golang123" {
			fmt.Println("Login berhasil")
			break
		}
		attempts++
		fmt.Println("Password salah! Sisa percobaan: %d\n", maxAttempts-attempts)
	}
	if attempts == maxAttempts {
		fmt.Println("Login gagal")
	}
}
