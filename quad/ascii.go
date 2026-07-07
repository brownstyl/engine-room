package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {

	bannerFile, _ := os.ReadFile("standard.txt")

	slice := strings.Split(string(bannerFile), "\n")
	for _, value := range slice {
		fmt.Println(value)
	}

}
