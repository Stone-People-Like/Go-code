package main

import (
	"fmt"
	"math/rand/v2"
)

func main() {
	answer := rand.IntN(100) + 1
outer:
	for {
		var n int
		fmt.Scan(&n)
		switch {
		case n > answer:
			fmt.Println("猜大了")
		case n < answer:
			fmt.Println("猜小了")
		case n == answer:
			fmt.Println("答案正确,游戏结束")
			break outer
		}
	}
}
