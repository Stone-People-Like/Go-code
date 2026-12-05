package main

import "fmt"

func main() {
	for i := 1; i <= 50; i++ {
		if i%7 == 0 || i%10 == 7 {
			fmt.Println("过")
		} else {
			fmt.Println(i)
		}
	}
}
