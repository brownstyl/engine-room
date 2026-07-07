package engine

import (
	"fmt"
	"strconv"
	"strings"
)

func ToUpper(s string) string {
	str := []rune(s)
	for i := 0; i < len(str); i++ {
		if str[i] >= 'a' && str[i] <= 'z' {
			str[i] = str[i] - 32
		}
	}
	return string(str)
}

func ToLower(s string) string {
	str := []rune(s)
	for i := 0; i < len(str); i++ {
		if str[i] >= 'A' && str[i] <= 'Z' {
			str[i] = str[i] + 32
		}
	}
	return string(str)
}

func Hexdecimal(s string) string {
	data, err := strconv.ParseInt(s, 16, 64)
	if err != nil {
		fmt.Println("Invalid hex")

	}
	return strconv.Itoa(int(data))
}

func Binary(s string) string {
	data, err := strconv.ParseInt(s, 2, 64)
	if err != nil {
		fmt.Println("Invalid Binary")
	}
	return strconv.Itoa(int(data))
}

func Capitalizeword(s string) string {
	if s =="" {
		return s
	}
	str := []rune(s)
	for i := 0; i < len(str); i++ {
		if str[0] >= 'a' && str[0] <= 'z' {
			str[0]= str[0]-32
		}else if s[i] >= 'A' && s[i] <= 'Z' {
			str[i] = str[i]+32
		}
	}
	return string(str)
}

func UppcaseString(token []string, num int, m int){
	start := num - m
	if start < 0 {
		start = 0
	}
	for j := start; j < num; j++ {
		token[j] = strings.ToUpper(token[j])
	}
}

func LowerString(token []string, num int, m int) {
	start := num- m
	if start < 0 {
		start = 0
	}

	for j := start; j < num; j++ {
		token[j] = strings.ToLower(token[j])
	}
}

func CapitalizeString(token []string, num int, m int) {
	start := num-m 
	if start < 0 {
		start = 0 
	}
	for j := start; j < num; j++ {
		token[j]= Capitalizeword(token[j])
	}
}