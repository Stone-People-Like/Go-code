package main

import "fmt"

func main() {
	// 创建一个age的变量
	var age int = 90
	fmt.Println("I'm ", age, " age")
	age = 18
	fmt.Println("I'm ", age, " age")
	// 变量可以省略类型
	name := "张三"
	fmt.Println(name)

	// 一次声明多个变量
	var (
		city = "北京"
		like = "game"
	)
	fmt.Print("from ", city, " like ", like)
}
