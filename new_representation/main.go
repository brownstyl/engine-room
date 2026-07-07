package main

import (
	"fmt"
	"os"
	"strings"
)

// var ban = map[rune][]string{
// 	'1': {
// 		"  |  ",
// 		"  |  ",
// 		"  |  ",
// 		"  |  ",
// 		"  |  ",
// 		"  |  ",
// 		"  |  ",
// 		"  |  ",
// 	},
// 	'0': {
// 		" ________ ",
// 		"|         |",
// 		"|  	  |",
// 		"|  	  |",
// 		"|   	  |",
// 		"|  	  |",
// 		"|  	  |",
// 		"|________ |",
// 	},
// }

func RenderLine(input string, banner map[rune][]string) []string {

	var res []string
	for i := 0; i < 8; i++ {
		join := ""

		for _, ch := range input {
			join += banner[ch][i]
		}
		res = append(res, join)
	}
	return res
}

func main() {

	data, err := os.ReadFile("shadow.txt")

	if err != nil {
		fmt.Println(err)
		return
	}

	banner := map[rune][]string{}

	str := strings.Split(string(data), "\n")

	for ch := rune(48); ch <= 49; ch++ {

		start := int(ch-'0')*9 + 1

		end := start + 8

		banner[ch] = str[start:end]
	}

	r := RenderLine("01", banner)

	for _, ch := range r {
		fmt.Println(ch)
	}
}
