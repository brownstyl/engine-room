package main

import (
	"fmt"
	"strconv"
)

func Binary(num int) string {
	var newresult int
	var store []int

	for num > 0 {
		newresult = num % 2

		num = num / 2

		store = append(store, newresult)
	}

	result := ""

	for i := len(store) - 1; i >= 0; i-- {
		result += strconv.Itoa(store[i])
	}
	return result
}

func main() {
	str := 10
	fmt.Println(Binary(str))
}
