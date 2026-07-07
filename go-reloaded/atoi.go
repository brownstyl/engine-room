package main

import (
	"fmt"
	"regexp"
	"strings"
)

func Article(s string) string {
	str := strings.Fields(s)
	vowel := "aeiouAEIOU"
	for i := 0; i < len(str); i++ {
		if str[i] == "a" || str[i] == "A" && strings.ContainsAny(vowel, string(str[i+1])) {
			if str[i] == "a" {
				str[i] = "an"
			} else {
				str[i] = "An"
			}
		} else {
			if str[i] == "an" || str[i] == "An" && !strings.ContainsAny(vowel, string(str[i+1])) {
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

func Quote(str string) string {
	s := strings.Join(strings.Fields(str), " ")

	r1 := regexp.MustCompile(`'\s*(.*?)\s*'`)
	s = r1.ReplaceAllString(s, `'$1'`)

	r2 := regexp.MustCompile(`"\s*(.*?)\s*"`)
	s = r2.ReplaceAllString(s, `"$1"`)

	return s
}

func main() {
	str := `a  "apple fell from an tree" `
	str1 := `a    " apple"`
	str2 := `an    "boy"`
	fmt.Println(Article(Quote(str)))
	fmt.Println(Article(Quote(str1)))
	fmt.Println(Article(Quote(str2)))

}
