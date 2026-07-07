package main

import (
	"fmt"

)

func WordFrequency(s string) map[string]int {
	mapping := make(map[string]int)
	for _, v := range s {
		if mapping[string(v)] == '!'{
			continue
		}
		mapping[string(v)]++
	}
	return mapping
}

func main() {
	str := "hello hello!"
	my := WordFrequency(str)
	fmt.Println(my)
	
}