package exam

import (
	"errors"
)

//Implementasikan custom error ErrorInvalidInput dengan pesan "input harus angka positif"

type ErrorInvalidInput struct {
	Pesan string
	Kode  int
}

type ErrorNegativeDivision struct {
	Pesan string
	Kode  int
}

func (e ErrorNegativeDivision) Error() string {
	return e.Pesan
}

func (p ErrorInvalidInput) Error() string {
	return p.Pesan
}

func cekUmur(umur int) error {
	if umur < 17 {
		return errors.New("Umur anda kurang dari 17 tahun")
	}
	return nil
}

func inputMustPositif(input int) (int, error) {
	if input <= 0 {
		return 0, ErrorInvalidInput{Pesan: "input harus angka positif", Kode: 1}
	}
	return input, nil
}

func pembagian(a, b int) (int, error) {
	if a < 0 || b < 0 {
		return 0, ErrorNegativeDivision{Pesan: "input harus positif", Kode: 2}
	}
	if b == 0 {
		return 0, errors.New("Division by zero")
	}
	return a / b, nil
}
