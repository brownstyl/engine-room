package main

import (
	"fmt"
	"strings"
)

func mostFrequent(s string) (rune, int) {
	max := 0
	r := rune(0)
	for _, char := range s {
		count := strings.Count(s, string(char))
		if count > max {
			max = count
			r = char
		}

	}
	return r, max

}

func frequency(s string) (rune, int) {
	mapping := make(map[rune]int)
	max := 0
	var result rune
	for _, ch := range s {
		mapping[ch]++
		for char, count := range mapping {
			if count > max {
				max = count
				result = char

			}

		}
	}
	return result, max
}

func main() {
	str := "helloooo"
	fmt.Println(frequency(str))
}
