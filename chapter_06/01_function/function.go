package main

import (
	"fmt"
)

func isPrime(a int) {
	flag := 0

	for i := 2; i*i <= a; i++ {
		if a%i == 0 {
			flag = 1
			break
		}
	}
	if flag == 0 {
		fmt.Print(a, "是质数")
	}
}

func main() {
	var number int
	fmt.Scan(&number)
	isPrime(number)
}
