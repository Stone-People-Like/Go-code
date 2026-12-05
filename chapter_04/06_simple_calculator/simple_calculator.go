package main

import "fmt"

func main() {
	var (
		a float64
		b string
		c float64
	)
	fmt.Scan(&a, &b, &c)

	switch b {
	case "+":
		fmt.Print(a + c)
	case "-":
		fmt.Print(a - c)
	case "*":
		fmt.Print(a * c)
	case "/":
		if c == 0 {
			fmt.Print("分母不为零")
		} else {
			fmt.Print(a / c)
		}
	default:
		fmt.Print("请输入正确的运算符")
	}
}
