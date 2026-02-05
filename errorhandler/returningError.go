package errorhandler

import "os"

//Returning Errors
//Prinsip:
//Fungsi yang mungkin gagal harus mengembalikan nilai error (biasanya sebagai nilai return terakhir).
//Konvensi Penamaan:
//Variabel untuk error sering dinamai err.

func bacaFile(namaFile string) ([]byte, error) {
	data, err := os.ReadFile(namaFile)
	if err != nil {
		return nil, err // Mengembalikan error
	}
	return data, nil
}
