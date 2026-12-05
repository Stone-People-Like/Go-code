package main

import "fmt"

func main() {
	name := "zhangsna"
	if n := len(name); n > 5 { //n 的生命周期只有在 if 判断内
		fmt.Print("yes")
	} else {
		fmt.Print("no")
	}
}
