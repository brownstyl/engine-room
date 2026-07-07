package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) != 2 {
		panic("error, argumant needs to be up to 2.")

	}

	input := os.Args[1]

	switch input {
	case "\n":
		fmt.Println()

	case "":
		fmt.Println("")
	}

	fmt.Println(Ascii(input))
}

func Ascii(s string) string {
	data, err := os.ReadFile("stand.txt")
	if err != nil {
		fmt.Println("an error occured ")
	}

	if len(data) == 0 {
		return ""
	}

	mapp := strings.Split(string(data), "\n")
	spl := strings.Split(s, "\\n")
	result := ""

	for _, v := range spl {
		for i := 0; i < 8; i++ {
			for _, n := range v {
				if n < 32 || n > 126 {
					continue
				}
				result += mapp[i+(int(n-32)*9)+1]
			}
			result += "\n"
		}
	}
	return result

}
