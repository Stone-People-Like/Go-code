package main

import "fmt"

const height = 176//常量一般在 main 函数之前定义
func main() {
	//用 const 声明的就是常量
	const Pi =3.14
	// Pi = 3   常量不可以被更改，改了就会导致编译错误
	fmt.Print(Pi)
}
