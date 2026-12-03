package main

import "fmt"

func main() {
	//完成信息录入
	var (
		name   string
		age    int
		height float64
	)
	fmt.Println("按照姓名，年龄，身高的顺序输入")
	fmt.Scan(&name, &age, &height)
	fmt.Println("+-----------------+")
	fmt.Print("|")
	fmt.Println("姓名：", name)
	fmt.Print("|")
	fmt.Println("年龄：", age)
	fmt.Print("|")
	fmt.Println("身高：", height)
	fmt.Print("|")
	fmt.Println("明年：", age+1)
	fmt.Println("+-----------------+")
}
