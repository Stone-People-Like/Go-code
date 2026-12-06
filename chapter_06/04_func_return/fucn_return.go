package main

import "fmt"

func maxNum(a, b, c int) (int, int) {
	max := a
	min := a
	if b > max {
		max = b
	}
	if c > max {
		max = c
	}

	if b < min {
		min = b
	}
	if c < min {
		min = c
	}
	return max, min
}

func main() {
	var (
		a int
		b int
		c int
	)
	fmt.Scan(&a, &b, &c)
	_, hi := maxNum(a, b, c)
	fmt.Print(hi)
}
