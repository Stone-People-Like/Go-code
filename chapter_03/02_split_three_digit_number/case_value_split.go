package main

import (
	"fmt"
)

func main() {
	// 输入一个三位数字把每一位都拆出来
	var number int
	fmt.Scan(&number)
	fmt.Println("百位：", number/100)
	fmt.Println("十位：", number/10%10)
	fmt.Println("个位：", number%10)
}
