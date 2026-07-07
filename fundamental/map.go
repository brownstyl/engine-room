package main

import "fmt"



func main() {
	word := "hello"

	mapping := make(map[rune]int)

	//str := []rune(word)

	for _, v := range word {
		mapping[v]++
	}
	for i, ch := range mapping {
		fmt.Println(string(i), ch)
	}
}
