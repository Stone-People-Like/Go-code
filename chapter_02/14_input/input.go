package main

import "fmt"
func main() {
	var (
		// age int
		name string
		score int
	)
	// fmt.Println("请输入你的年龄:")
	// fmt.Scan(&age)
	// fmt.Print("你今年 ",age+1," 周岁了")
	//
	fmt.Scan(&name,&score)
	fmt.Print(name,"考了",score,"分")
}
