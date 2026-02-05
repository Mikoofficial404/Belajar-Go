package operator

import "fmt"

func main() {
	a := true
	b := false

	// Operator AND
	fmt.Println("a && b:", a && b) // Output: false
	fmt.Println("a && a:", a && a) // Output: true

	// Operator OR
	fmt.Println("a || b:", a || b) // Output: true
	fmt.Println("b || b:", b || b) // Output: false

	// Operator NOT
	fmt.Println("!a:", !a) // Output: false
	fmt.Println("!b:", !b) // Output: true

	umur := 20
	punyaSim := true

	bisaMenyetir := umur >= 18 && punyaSim
	fmt.Println("bisaMenyetir:", bisaMenyetir) // Output: true

	// Contoh dengan OR
	isWekeend := true
	isLibur := false
	bisaLiburan := isWekeend || isLibur
	fmt.Println("bisaLiburan:", bisaLiburan) // Output: true

	//// Untuk AND (&&): jika operand pertama false, operand kedua tidak dievaluasi
	//false && fmt.Println("Ini tidak akan tercetak") // Tidak tercetak
	//
	//// Untuk OR (||): jika operand pertama true, operand kedua tidak dievaluasi
	//true || fmt.Println("Ini tidak akan tercetak") // Tidak tercetak

	x := 0
	if x != 0 && 10/x > 1 {
		fmt.Println("Kondisi terpenuhi")
	}
	// Aman dari division by zero karena short-circuit
}
