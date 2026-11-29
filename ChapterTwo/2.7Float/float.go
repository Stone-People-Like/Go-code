package main

import "fmt"
func main() {
	//可以输入小数
	var a float64 //占用64位 float32 一般不采用
	fmt.Scan(&a)
	fmt.Print(a)

	b := 0.1
	c := 0.2
	fmt.Print(b+c)//不会出现 0.3 因为会精度丢失
}
