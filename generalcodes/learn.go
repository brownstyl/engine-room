package main

import (
	"fmt"
	"strings"
)

func CountVowel(s string) int {
	count := 0

	for _, ch := range s {
		char := strings.ToLower(string(ch))
		if char == "a" || char == "e" || char == "i" || char == "o" || char == "u" {
			count++
		}
	}
	return count
}

func CountCharacter(s string) int {
	count := 0
	for range s {
		count++
	}
	return count
}

func Max(input []int) int {
	var res int

	for i, ch := range input {
		if ch %2 == i && ch < 0{
			res = ch
		}
	}
	return res
}

func main() {

	fmt.Println(Max([]int{3, 4, 5, 6, 9}))

	//fmt.Println(CountVowel("HeEllo\nworld"))
}
