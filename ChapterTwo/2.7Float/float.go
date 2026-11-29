package main

import "fmt"
func main() {
	//可以输入小数
	var a float64 //占用64位 float32 一般不采用
	fmt.Scan(&a)
	fmt.Print(a)
}
