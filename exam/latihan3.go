package exam

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Println("\n Main Menu:")
		fmt.Println("1. Tambah")
		fmt.Println("2. Kurang")
		fmt.Println("3. Kali")
		fmt.Println("4. Bagi")
		fmt.Println("5. Keluar")

		fmt.Println("Masukan Pilihan Anda:")
		input, _ := reader.ReadString('\n')
		pilihan, err := strconv.Atoi(strings.TrimSpace(input))
		if err != nil {
			fmt.Println("Input harus angka!")
			continue
		}

		if pilihan == 5 {
			fmt.Println("Anda memilih Keluar")
			return
		}
		switch pilihan {
		case 1:
			fmt.Println("Anda memilih Tambah")
		case 2:
			fmt.Println("Anda memilih Kurang")
		case 3:
			fmt.Println("Anda memilih Kali")
		case 4:
			fmt.Println("Anda memilih Bagi")
		case 5:
			fmt.Println("Anda memilih Keluar")
			return
		default:
			fmt.Println("Pilihan tidak ada")
		}
	}
}
