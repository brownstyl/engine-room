package main

import "fmt"

func Hex(input string) int {
	result := 0

	for _, value := range input {

		 if !(value >= '0' && value <= '9'|| value >= 'a'&& value <= 'f'|| value >= 'A'&& value <= 'F') {
			fmt.Println("Error occured duringg conversion,")
			return 0
		 }
		
		if value >= 'A' && value <= 'F' {
			value = value - 'A' + 10

		} else {
			if value >= 'a' && value <= 'f' {
				value = value - 'a' + 10
			}
		}
		if value >= '0' && value <= '9' {
			value = value - '0'
		}
		
		result = result*16 + int(value)
	}
	return result

}

func main() {
	str := "f"
	fmt.Println(Hex(str))

}
