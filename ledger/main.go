package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {

	// str := [][]string{
	// 	{"A0", "A1", "A2", "A3"},
	// 	{"B0", "B1", "B2", "B3"},
	// 	{"C0", "C2", "C3", "C4"},
	// }

	input := "I LOVE CODING"

	data, err := os.ReadFile("stand.txt")
	if err != nil {
		fmt.Println("error", err)
		return
	}
	str := strings.Split(string(data), "\n")

	colors := []string{"\033[1;30m", "\033[1;31m", "\033[1;32m", "\033[1;33m", "\033[1;34m", "\033[1;35m", "\033[1;36m", "\033[1;37m", "\033[1;30m"}
	for _, prick := range strings.Split(input, "\n") {
		for i := 0; i <= 8; i++ {
			for _, char := range prick {
				font := int(char-32)*9 + i
				if font < len(str) {
					fmt.Printf(colors[i]+"%s\033[0m", str[font])
				}

			}
			fmt.Println()

		}
		fmt.Println()
	}

}
