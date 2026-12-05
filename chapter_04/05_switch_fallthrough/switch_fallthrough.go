package main

import "fmt"

func main() {
	a := 1
	switch {
	case a > 2:
		fmt.Print(2)
		fallthrough
	case a > 1:
		fmt.Print(1)
		fallthrough
	case a > 0:
		fmt.Print(0)
		fallthrough
	default:
		fmt.Print("no")
	}
}
