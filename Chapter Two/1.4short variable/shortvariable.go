package main

import "fmt"

func main() {
	// 短变量声明
	name := "张三"
	fmt.Print(name)
	//可以一块声明
	age, height, like := 18, 184, "game"
	fmt.Print(age, height, like)
}
