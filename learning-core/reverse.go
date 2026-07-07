//new reverse  kinda...

package main

import (
	"fmt"
	"strings"
)

func Reverse(s string) string {
	str := strings.Fields(s)
	for i := 0; i < len(str); i++ {
		if str[i] == "(rev)" {
			str = append(str[:i], str[i+1:]...)
			i--
			for i, j := 0, len(str)-1; i < j; i, j = i+1, j-1 {
				str[i], str[j] = str[j], str[i]
			}
		}

	}
	return strings.Join(str, " ")
}

func Reverse2(s []string) []string {
	for i := 0; i < len(s); i++ {
		if s[i] == "(rev)" {
			s = append(s[:i], s[i+1:]...)
			i--
			for k, j := 0, len(s)-1; k < j; k, j = k+1, j-1 {
				s[k], s[j] = s[j], s[k]
			}
		}

	}
	return s
}

func main() {
	str := "roland goland (rev) code"
	fmt.Println(Reverse(str))
}
