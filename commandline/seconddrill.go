package main

import (
	"os"
)

func reverse(s string) string {
	str := []rune(s)

	for i, j := 0, len(str)-1; i < j; i, j = i+1, j-1 {
		str[i], str[j] = str[j], str[i]
	}
	return string(str)
}
func Reverse(s string) string {
	res := ""
	str := []rune(s)
	for i := 0; i < len(str); i++ {
		res = string(str[i]) + res
	}
	return res
}

func RReverse(s string) string {
	str := []rune(s)
	var res []rune

	for i := len(str) - 1; i >= 0; i-- {

		res = append(res, str[i])

	}
	return string(res)
}

func COuntRepeatedwords(s, key string) int {

	ot := 0

	for _, ch := range s {
		if string(ch) == key {
			ot++
		}
	}

	return ot
}

func main() {
	// args := os.Args[1:]

	// if len(args) != 1 {
	// 	return
	// }
	// str := RReverse(args[0])
	// println(str)

	args := os.Args[1:]

	if len(args) != 2 {
		return
	}
	first := (args[0])
	key := args[1]
	second := COuntRepeatedwords(first, key)
	println(second)

}
