package main

import (
	"fmt"
	"strings"
)

func AtoAn(s string) string {
	str := strings.Fields(s)

	vowel := "aeiouhAEIOUH"
	for i := 0; i < len(str); i++ {
		if str[i] == "a" || str[i] == "A" && strings.ContainsAny(vowel, string(str[i+1][0])) {
			if str[i] == "a" {
				str[i] = "an"

			} else {
				str[i] = "An"
			}
		} else {
			if str[i] == "an" || str[i] == "An" && !(strings.ContainsAny(vowel, string(str[i+1][0]))) {
				if str[i] == "an" {
					str[i] = "a"

				} else {
					str[i] = "A"
				}
			}
		}
	}
	return strings.Join(str, " ")
}

func main() {
	str := "i have a apple and my mother bought me An dragon lastweek"
	fmt.Println(AtoAn(str))
}
