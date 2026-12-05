package main

import "fmt"

func main() {
	var a int
	fmt.Scan(&a)
	switch a {
	case 1:
		fmt.Print("1")
	case 2:
		fmt.Print("2")
	default:
		fmt.Print("no")
	}
}
