package exam

import "fmt"

type Rectangle struct {
	len, wid int
}


func (v Rectangle) Abs() int{
	hasil := v.len * v.wid
	return hasil
}

func main(){
	v := Rectangle{3,4}
	fmt.Println(v.Abs())
}