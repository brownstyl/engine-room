// Your first slice drill
// TASK

// Write a program that:

// Creates:
// nums := []int{10,20,30,40,50}
// Prints:
// value
// index
// Then creates:
// part := nums[1:4]
// Print BOTH:
// nums
// part
// Modify:
// part[0] = 999
// Print BOTH again.

package main

import "fmt"

func main() {
	nums := []int{10, 20, 30, 40, 50}
	part := nums[1:4]

	fmt.Println("nums", nums)
	fmt.Println("parts", part)
	fmt.Println()

	part[0] = 999
	part = append(part, 777)
	part = append(part, 888)

	fmt.Println("nums", nums)
	fmt.Println("parts", part)

}
