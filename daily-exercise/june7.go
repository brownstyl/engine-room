package main

import (
	"fmt"
	"sort"
	//"strings"
)

func uniqueGrouped(words []string) map[int][]string {

	mapping := map[int][]string{}

	for _, ch := range words {
		length := len(ch)
		mapping[length] = []string{}
		for _, val := range mapping[length] {
			//join := strings.Join(val, " ")

			if val == ch {
				mapping[length] = append(mapping[length], val)
			}
		}
	}

	return mapping
}

func Reverse(num []int) []int {
	sort.Sort(sort.Reverse(sort.IntSlice(num)))
	return num
}

func orderlist(num []int) []int {
	sort.Ints(num)
	return num
}

func main() {
	str := []string{"go", "hi", "go", "cat", "cat"}
	fmt.Println(uniqueGrouped(str))

	list := []int{9, 1, 2, 3, 5, 6}
	fmt.Println(Reverse(list))

	order := []int{9, 1, 2, 3, 5, 6}
	fmt.Println(orderlist(order))
}

//
