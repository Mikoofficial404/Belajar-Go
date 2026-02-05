package fungsi

import "fmt"

// Return values diberi nama
func hitungLuasLingkaran(jariJari float64) (keliling, luas float64) {
	const pi = 3.14159
	keliling = 2 * pi * jariJari
	luas = pi * jariJari * jariJari
	return // naked return
}

func hitungStatistik(angka []int) (min, max, rata float64) {
	if len(angka) == 0 {
		return // return zero values
	}

	min = float64(angka[0])
	max = float64(angka[0])
	total := 0

	for _, v := range angka {
		if float64(v) < min {
			min = float64(v)
		}
		if float64(v) > max {
			max = float64(v)
		}
		total += v
	}

	rata = float64(total) / float64(len(angka))
	return
}

func fungsi() {
	kel, luas := hitungLuasLingkaran(7)
	fmt.Printf("Keliling: %.2f, Luas: %.2f\n", kel, luas)

	data := []int{10, 20, 5, 30}
	minimum, maksimum, rataRata := hitungStatistik(data)
	fmt.Printf("Min: %.0f, Max: %.0f, Rata-rata: %.2f\n", minimum, maksimum, rataRata)

}
