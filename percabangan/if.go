package percabangan

import "fmt"

func percabangan() {
	umur := 18
	nilai := 65

	if umur >= 18 {
		fmt.Println("Umur anda adalah", umur)
	}

	if nilai >= 70 {
		fmt.Println("Anda lulus")
	} else {
		fmt.Println("Anda tidak lulus")
	}

	// Inisialisasi variabel langsung di if statement
	if skor := 80; skor >= 70 {
		fmt.Println("Anda lulus")
		fmt.Println("Skor anda adalah", skor)
	} else {
		fmt.Println("Anda tidak lulus")
	}

	nilai1 := 75

	if nilai1 >= 90 {
		fmt.Println("Grade: A")
	} else if nilai1 >= 80 {
		fmt.Println("Grade: B")
	} else if nilai1 >= 70 {
		fmt.Println("Grade: C")
	} else if nilai1 >= 60 {
		fmt.Println("Grade: D")
	} else {
		fmt.Println("Grade: E")
	}

	username := "admin"
	password := "12345"

	if username == "" {
		fmt.Println("Username tidak boleh kosong")
	} else if password == "" {
		fmt.Println("Password tidak boleh kosong")
	} else if username == "admin" && password == "12345" {
		fmt.Println("Login berhasil")
	} else {
		fmt.Println("Login gagal")
	}
}
