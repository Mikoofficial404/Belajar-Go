package exam

import "fmt"

func HitungVolumeKubus(sisi int) int {
	volume := sisi * sisi * sisi
	return  volume
}

func HitungLuasSegitiga(alas , tinggi float64) float64 {
	faktor := 0.5
	alasTinggi := faktor * alas * tinggi
	return alasTinggi
}

func prima(nilai int) bool {
	isPrima := true
	if nilai <= 1 {
			isPrima = false
		}
	for j := 2; j < nilai; j++ {
		if nilai% j == 0 {
			isPrima = false
			break
		}

	}
	if isPrima {
		return true
	} else {
		return false
	}
}



func main (){
	hasil := HitungVolumeKubus(5)
	fmt.Println(hasil)

	result := HitungLuasSegitiga(10.0, 10.0)
	fmt.Println(result)

	for i := 1; i <= 50; i++ {
		if prima(i) {
			fmt.Println(i, "adalah bilangan prima")
		}else {
			fmt.Println(i, "bukan bilangan prima")
		}
	}
	
}