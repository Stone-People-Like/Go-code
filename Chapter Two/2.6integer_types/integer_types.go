package main

import "fmt"

func main() {
	var a int = -5
	var b uint = 5

	fmt.Println(a) // -5
	fmt.Println(b) // 5

	// 但 uint 不能存负数：
	// var c uint = -1 // 这行会编译报错

	// 把负数强转成 uint，会变成一个很大的数
	fmt.Println(uint(a)) // 18446744073709551611（64 位平台）
}
