package main

import "fmt"

func main() {
	i := 5
	//i++是一个语句，不是一个值
	i++ //自己加一
	fmt.Println(i)
	i-- //自己减一
	i--
	i--
	fmt.Println(i)
}
