package main

import "fmt"

func maxNum(a, b, c int) (lo, hi int) {
	lo, hi = a, a
	if b > hi {
		hi = b
	}
	if c > hi {
		hi = c
	}
	if b < lo {
		lo = b
	}
	if c < lo {
		lo = c
	}
	return
}

func main() {
	var (
		a int
		b int
		c int
	)
	fmt.Scan(&a, &b, &c)
	q, r := maxNum(a, b, c)
	fmt.Print(q, r)
}
