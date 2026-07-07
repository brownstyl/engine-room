package main

import (
	"fmt"
)

func main() {
	for i := 32; i <= 126; i++ {
		str := byte(i)
		fmt.Println(string(str))
	}
}