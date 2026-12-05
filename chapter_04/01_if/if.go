package main

import (
	"fmt"
)

func main() {
	bmi := 26
	//条件必须是 bool 类型的
	if bmi > 24 { //if 语句不能换行写，同时不用括号也可以
		fmt.Print("你该注意体重了")
	}
}
