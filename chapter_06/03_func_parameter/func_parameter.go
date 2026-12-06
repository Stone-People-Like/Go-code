package main

import "fmt"

func printRow(ch string, n int) {
	for range n {
		fmt.Printf("%s", ch)
	}
}

func main() {
	var (
		ch string
		n  int
	)
	fmt.Scan(&ch, &n)
	printRow(ch, n)
}
