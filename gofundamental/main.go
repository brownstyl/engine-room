package main

import (
	"fmt"
	"strings"
)

func countWordFrequencies(words []string) map[string]int {

	if len(words) == 0 {
		return nil
	}
	m := make(map[string]int)

	for _, ch := range words {
		str := strings.ToLower(ch)
		m[str]++
	}
	// for char, count := range m {
	// 	fmt.Printf("%s %d", char, count)
	// }
	return m
}

func groupWordsByFirstLetter(words []string) map[string][]string {
	m := make(map[string][]string)

	for _, v := range words {
		if v == "" {
			continue
		}
		firstword := string(v[0])

		m[firstword] = append(m[firstword], v)
	}
	return m
}

func groupEvenOdd(nums []int) map[string][]int {

	m := make(map[string][]int)

	for _, i := range nums {

		evennumbers := "even"
		oddnumbers := "odd"

		if i%2 == 0 {
			m[evennumbers] = append(m[evennumbers], i)
		} else {
			m[oddnumbers] = append(m[oddnumbers], i)
		}
	}

	return m
}

func main() {

	in := []int{1, 2, 3, 4, 5, 6}
	fmt.Println(groupEvenOdd(in))
	//	1

	// words := []string{"Go", "java", "go", "python", "go", "java"}
	// data := countWordFrequencies(words)
	// for char, count := range data {
	// 	fmt.Printf("%s : %d \n", char, count)
	// }

	w := []string{"apple", "ant", "banana", "ball"}
	data := groupWordsByFirstLetter(w)
	fmt.Println(data)
	// s := []string{"Hello", "there", "how", "are", "you"}

	// m := map[string]int{}

	// for index, value := range s {
	// 	m[value] = index
	// }

	// m["Hello"] = 404
	// m["Gabriel"] = 4

	// delete(m, "how")

	// if _, ok := m["how"]; !ok {
	// 	fmt.Println("Key not found")
	// }

	// fmt.Printf("%#v", m)
}
