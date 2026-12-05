package main

import (
	"fmt"
)

func main() {
	bmi := 26
	//go里面没有三元运算符
	if bmi > 24 {
		fmt.Print("yes")
	} else if bmi > 20 {
		fmt.Print("no")
	} else {
		fmt.Print("mayble")
	}
}
