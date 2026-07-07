package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("chech your argument, and make sure it's up to 2")
	}
	input := os.Args[1]
	fmt.Println(AsciiArt(input))
}
func AsciiArt(input string) string {
	leading, err := os.ReadFile("standard.txt")
		if err != nil {
			fmt.Println("error occured", err)
			return ""
		}
	
		filename := strings.Split(string(leading), "\n")
		headmiss := strings.Split(input, "\\n")
		result := ""

		for _, v := range headmiss {
			for i := 0; i < 8; i++ {
				for _, char := range v {
					result += filename[i+(int(char - ' ')*9)+1]
				}
				result += "\n"
			}
		}
		return result
}