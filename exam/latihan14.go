package exam

import "fmt"

// Latihan 4:
// Buat interface composition ReaderWriter yang menggabungkan Reader dengan method Read()
//dan Writer dengan method Write().
//Implementasikan untuk struct File dan sertakan method tambahan Close().

type Reader interface {
	Read() string
}

type Writer interface {
	Write(s string)
}

type ReaderWriter interface {
	Reader
	Writer
}

type File struct {
	Name    string
	Content string
}

func (f *File) Read() string {
	return f.Content
}

func (f *File) Write(s string) {
	f.Content = s
	fmt.Printf("File '%s' berhasil diupdate.\n", f.Name)
}

func (f *File) Close() {
	fmt.Printf("File '%s' telah ditutup.\n", f.Name)
}

func main() {
	// Buat file
	f := File{}

	// Input data
	fmt.Print("Masukkan nama file: ")
	fmt.Scanln(&f.Name)

	fmt.Print("Masukkan isi file: ")
	fmt.Scanln(&f.Content)

	// Gunakan interface ReaderWriter
	var rw ReaderWriter = &f

	// Baca isi file
	fmt.Println("Isi file:", rw.Read())

	// Tulis ulang isi file
	rw.Write("Isi file baru")

	// Baca lagi untuk bukti berubah
	fmt.Println("Isi file setelah diubah:", rw.Read())

	// Tutup file (method tambahan, bukan dari interface)
	f.Close()
}
