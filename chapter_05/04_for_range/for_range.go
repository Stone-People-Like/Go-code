package main

import "fmt"

func main() {
	//简单的循环写法
	for v := range 10 {
		fmt.Println(v)
	}
	//只是循环十次
	for range 10 {
		fmt.Print("yes\n")
	}
	//便利字符串
	for i, v := range "yeslike" {
		fmt.Printf("%d %c", i, v)
	}
}
