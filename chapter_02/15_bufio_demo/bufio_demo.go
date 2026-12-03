package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	fmt.Print("请输入你的姓名：")

	receive := bufio.NewScanner(os.Stdin)

	receive.Scan()
	line := receive.Text()
	fmt.Println("你好，", line)

}
