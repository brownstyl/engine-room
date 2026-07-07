package main

import (
	"fmt"
	"strings"
)

func Lastcharacters(s string) string {
	str := []rune(s)
	var result []string

	for i := 0; i < len(str); i++ {
		if i > 0 && str[i] == ' ' {
			result = append(result, string(str[:i-1]))
		}
	}

	// handle last word ONCE
	if len(str) > 0 && str[len(str)-1] != ' ' {
		result = append(result, string(str[len(str)-1]))
	}

	return strings.Join(result, " ")
}

//2nd method 

func Lastletters(s string)[] string {
	str := strings.Fields(s)
	var result []string

	for _, v := range str {
		lastindex := v[:len(v)-1]
		
		result = append(result, string(lastindex))
	}
	return result
}

func main() {
	str := "my name is gab"
	fmt.Println(Lastletters(str))
}
