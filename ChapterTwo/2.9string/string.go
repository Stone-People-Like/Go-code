package main

import "fmt"
func main() {

	//用··括起来的的都是原样字符串里面的内容会被直接打印
	fmt.Println(`我是原样
			  字符
			  串`)

	//常见的字符串的声明
	var name string
	fmt.Scan(&name)
	fmt.Print(name)

	// a := 'zhangsan' 只能用双引号字符串
	a := "zhangsan"
	fmt.Print(a)
}
