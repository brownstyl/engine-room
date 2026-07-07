package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("Argument format: go run . then your text and your font.")
		return
	}

	input := os.Args[1]
	font := os.Args[2]

	//son := string(input)

	in := strings.Split(input, "\\n")

	res := ""

	// for _, v := range font {
	// 	s := string(v)

	switch font {
	case "standard":
		data, err := os.ReadFile("standard.txt")
		if err != nil {
			fmt.Println("an error occured while reading your file%w", err)
			return
		}
		con := string(data)
		str := strings.Split(con, "\n")

		for _, v := range in {
			for i := 0; i < 8; i++ {
				for _, char := range v {
					res += str[int(char-' ')*9+1+i]
				}
				res += "\n"

			}

		}

	case "shadow":
		data, err := os.ReadFile("shadow.txt")
		if err != nil {
			fmt.Println("an error occured while reading your file%w", err)
			return
		}
		con := string(data)
		str := strings.Split(con, "\n")

		for _, v := range in {
			for i := 0; i < 8; i++ {
				for _, char := range v {
					res += str[int(char-' ')*9+1+i]
				}
				res += "\n"
			}
		}

	case "thinkatoy":
		data, err := os.ReadFile("thinkatoy.txt")
		if err != nil {
			fmt.Println("an error occured while reading your file%w", err)
			return
		}
		con := string(data)
		str := strings.Split(con, "\n")

		for _, v := range in {
			for i := 0; i < 8; i++ {
				for _, char := range v {
					res += str[int(char-' ')*9+1+i]
				}
				res += "\n"
			}
		}

	}
	fmt.Print(res)

}
