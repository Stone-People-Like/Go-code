package main

import "fmt"

func main() {
	var (
		heght  float64
		weight float64
	)
	fmt.Scan(&heght, &weight)
	BMI := weight / (heght * heght)
	fmt.Print(BMI)
}
