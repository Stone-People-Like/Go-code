package main

import "fmt"

func main() {
	var only float64
	only = 10000
	day := 0
	for only < 20000 {
		only *= 1.05
		day++
	}
	fmt.Print(day)
}
