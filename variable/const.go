package variable

import "fmt"

// Konstanta di Level Package:
const AppName = "My Aplication"
const AppVersion = "1.0.0"

func main() {

	const phi = 3.14159265359
	const nama = "Golang"
	const phi1 float64 = 3.14159
	const maksimalUsia int = 100

	fmt.Println("phi", phi)
	fmt.Println("nama", nama)
	fmt.Println("phi1", phi1)
	fmt.Println("maksimalUsia", maksimalUsia)

	// phi = 3.14  // ERROR: cannot assign to phi
}
