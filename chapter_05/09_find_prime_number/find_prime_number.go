package main

import "fmt"

func main() {
	// n := 3

	for j := 2; j < 100; j++ {
		flage := 0
		for i := 2; i*i <= j; i++ {
			if j%i == 0 {
				flage = 1
				break
			}
		}
		if flage == 0 {
			fmt.Println(j)
		}
	}

}
