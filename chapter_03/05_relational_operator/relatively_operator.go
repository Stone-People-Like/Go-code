package main

import "fmt"

func main() {
	a, b := 4, 5

	//跟数学里面的比较运算符一样，返回值是 true 和 flase
	fmt.Println(a > b)
	fmt.Println(a < b)
	fmt.Println(a >= b)
	fmt.Println(a <= b)
	fmt.Println(a == b)
	fmt.Println(a != b)
	//字符串也能进行比较
	apple, bannner := "apple", "banner"
	fmt.Println(apple > bannner)
	//比较两边数据要一样
	// fmt.Println(a<bannner)
}
