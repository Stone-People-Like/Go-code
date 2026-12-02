package main

import "fmt"

func main() {
	a := 12
	b := 9.9
	// sum := a+b  会报错因为 GO 不支持不同类型的变量进行运算
	fmt.Print(a + int(b))//需要使用 int 进行转换才可以运行
	fmt.Print(string(65))//输出 A 因为编码里面是大写的 A
	fmt.Print(int(b)) //会直接截断输出 9

	//fmt.Print(int(9.9))  会报错因为 9.9 是常量而 int 只能接收变量
}
