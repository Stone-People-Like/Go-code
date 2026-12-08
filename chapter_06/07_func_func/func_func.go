package main

import "fmt"

func add(a, b int) int {
	return a + b
}

func muil(a, b int) int {
	return a * b
}
func clie(a, b int, op func(int, int) int) int {
	return op(a, b)
}
func main() {
	fmt.Print(clie(2, 4, add))
	fmt.Print(clie(2, 4, muil))
}
