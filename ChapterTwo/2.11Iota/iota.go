package main

import "fmt"
//iota 编辑出来的只是单纯的 int 类型
const (
	Sunday = iota // 0
	Monday        // 1
	Tuesday       // 2
	Wednesday     // 3
	Thursday      // 4
	Friday        // 5
	Saturday      // 6
)
func main() {
	fmt.Println(Sunday)
}
