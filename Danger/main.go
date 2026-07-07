package main

import (
	"fmt"
)

//func Compress(s string) string {
// 	str := []byte(s)
// 	var son byte
// 	count := 0

// 	for i := 0; i < len(str); i++ {
// 		if str[i] >= 'a' && str[i] <= 'z' {
// 			count++
// 			if str[i] == son {
// 				son += str[i]
// 			}
// 			fmt.Printf("%c%d", son, count)

// 		}

// 	}
// 	return string(son)

// }

func Com(s string) string {
	lastletter := string(s[0])
	count := 0
	var res string
	for k, letter := range s {
		if string(letter) == lastletter {
			count++
			if k == len(s)-1 {
				res += lastletter + fmt.Sprint(count)
			}
			continue
		}
		res += lastletter + fmt.Sprint(count)
		lastletter = string(letter)
		count = 1

	}
	return res

}

func main() {
	str := "aaaabbaccc⚠️"
	fmt.Println(Com(str))
}

//a3b2c3
