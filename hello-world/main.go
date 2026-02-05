package main

import (
	f "fmt"       //Alias f
	_ "image/png" // Import untuk side effect saja
	"math"        //Package Math
	"time"
)

func main() {
	f.Println("Hello World!")
	f.Println(math.Pi)
	f.Println("Sekarang Waktu", time.Now())
}
