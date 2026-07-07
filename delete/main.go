package main

import "fmt"

func delete(s string, n int) string {
	str := []rune(s)

	for i := len(str) - n; i < len(str); i++ {
		str = append(str[:i],str[i+1:]...)
	}
	return string(str)
}

func del(s string, n int) string {
	str := []rune(s)

	for i := range str {
		if n == i {
			if str[i] == ' ' {
				continue
			}
			str = append(str[:i],str[i+1:]...)
			
		}
	}
	return string(str)
}

func main() {
	strv := "my !name is gabriel"

	fmt.Println(del(strv, 10))

}
