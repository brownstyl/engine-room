package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("error, usage: do go run . <text>")
		return
	}

	data, err := LoadBanner("standard.txt")
	if err != nil {
		fmt.Println("Oops! couldn't read your file... invalid .txt")
		return
	}

	h1 := os.Args[1]
	bann := GenerateArt(h1, data)
	fmt.Print(bann)

}
