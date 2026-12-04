package main

import (
	"fmt"
)

func main() {
	age := 30
	fmt.Println(age >= 18 && age <= 60)     // && 就是与运算符等同于 and
	fmt.Println(age < 18 || age > 60)       // || 就是或运算符等同于 Or
	fmt.Println(!true, !false, !(age > 18)) // ！ 就是取反运算符

	a, b := 10, 0
	fmt.Println(b != 0 && a/b > 2) //逻辑短路，如果 b 是 0 了就不会执行右边的代码了
}
