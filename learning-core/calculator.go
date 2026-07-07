package main

import (
	"fmt"
)

func addvalue(a, b int) int {
	return a + b
}

func subtract(a, b int) int {
	return a - b
}

func multiply(a, b int) int {

	return a * b
}

func divide(a, b int) int {
	if b == 0 {
		return 0
	}
	return a / b
}

func main() {
	fmt.Println(addvalue(2, 3))
	fmt.Println(subtract(4, 6))
	fmt.Println(multiply(6, 7))
	fmt.Println(divide(10, 2))
}
