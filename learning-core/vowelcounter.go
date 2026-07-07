package main

import (
	"fmt"
)

func vowelcounter(s string) int {
	str := []rune(s)
	count := 0
	for i := 0; i < len(str); i++ {
		if (str[i] == 'A' || str[i] == 'E' || str[i] == 'I' || str[i] == 'O' || str[i] == 'U') ||
			str[i] == 'a' || str[i] == 'e' || str[i] == 'i' || str[i] == 'o' || str[i] == 'u' {
			count++
		}
	}
	return count
}

//method 2


func SeconMethod(s string) int {
	vowel := "aeiou"
	count := 0

	for _, v := range s {
		for _, i := range vowel {
			if v == i {
				count++
			}
		}
		
	}
	return count
}

func main() {
	str := "im am a boy and i love orange a lot"
	fmt.Println(SeconMethod(str))
}
