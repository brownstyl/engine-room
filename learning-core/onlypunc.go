package main

import (
	"fmt"
)

func OnlyPunc(s string) string {

	result := []rune(s)
	var j int

	for _, v := range result {
		if !((v >= '!' && v <= '/') || (v >= 57 && v <= 64) || (v >= 91 && v <= 96) || (v >= 122 && v <= 126)) {
			continue
		} else {
			result[j] = v
			j++
		}

	}
	// var result string
	// for i := 0; i < len(s); i++ {
	// 	if s[i] >='a' && s[i] <= 'z' || s[i]== ' ' || s[i] >= 0&& s[i]<= 9{
	// 		continue

	// 	}else if !(s[i] >='a' && s[i] <= 'z') {
	// 		result += string(s[i])
	// 	}
	// }
	// return result
	result = result[:j]
	return string(result)
}

func main() {
	str := "m/,%$£y , nam@:e i1234567890s ode&)h!{}"
	fmt.Println(OnlyPunc(str))
}
