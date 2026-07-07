package main

import (
	"fmt"
)

func QuadA(x, y int) {

	for i := 1; i <= x; i++ {
		for j := 1; j <= y; j++ {
			if (i == 1 || i == x) && (j == 1 || j == y) {
				fmt.Print("o")

			} else if i == 1 || i == x {
				fmt.Print("-")
			} else if j == 1 || j == y {
				fmt.Print("|")
			} else {
				fmt.Print(" ")
			}
		}
		fmt.Println()

	}
}

func SolidRect(height, width int) {
	for i := 1; i <= height; i++ {
		for j := 1; j <= width; j++ {
			if i == 1 && j == 1 {
				fmt.Print("*")
			} else {
				print("*")
			}
		}
		fmt.Println()
	}
}

func main() {
	SolidRect(4, 5)
	QuadA(6, 10)
}
