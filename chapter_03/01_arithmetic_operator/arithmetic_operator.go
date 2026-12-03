package main

import (
	"fmt"
)

func main() {
	//算术运算符
	a, b := 3, 4       //整数之间的运算结果也只会是整数，只有两边的数据类型一致的时候才能进运算
	fmt.Println(a + b) //加法运算
	fmt.Println(a - b) //减法运算
	fmt.Println(a * b) //乘法运算
	fmt.Println(a % b) //取余运算
	fmt.Println(a / b) //除法运算，分母不能为零

	//课后练习
	var second int
	fmt.Scan(&second)
	fmt.Printf("%d分%d秒", second/60, second%60)
}
