package main

import "fmt"

func factorial(n int) int {
	mul := 1

	for i := 1; i <= n; i++ {
		mul *= i
	}
	return mul
}
func main() {
	result := factorial(3)
	fmt.Println(result)
}
