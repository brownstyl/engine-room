package main

import (
	"fmt"
	"strconv"
	"strings"
)

func Lowercase(s []string) []string {
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] == "(low," && i+1 < len(s) {
			numstr := strings.TrimSuffix(s[i+1], ")")
			s = append(s[:i], s[i+2:]...)
			data, err := strconv.Atoi(numstr)
				if err != nil {
					fmt.Println("error",err)
				}
			div := len(s) - data
			if div < 0 {
				div = 0
			}
			for j := div; j < i; j++ {
				s[j] = strings.ToLower(s[j])
			}

		}
	}
	return s
}

func uppercase(s string) string {
	str := []rune(s)
	for i := 0; i < len(str); i++ {
		if (i <= 0 || str[i-1] == ' ') && (str[i] >= 'a' && str[i] <= 'z') {

			str[i] = str[i] - 32

		}
	}
	return string(str)
}

func Upperlast(s string) string {
	str := []rune(s)
	for i := 0; i < len(str); i++ {
		if str[len(str)-1] >= 'a' && str[len(str)-1] <= 'z' {
			str[len(str)-1] = str[len(str)-1] - 32
		}
	}
	return string(str)
}

// one
func AlternatingCase(s string) string {
	str := []rune(s)

	for i := 0; i < len(str); i++ {
		if str[i] == ' ' {
			continue

		}
		if i%2 != 0 {
			if str[i] >= 'a' && str[i] <= 'z' {
				str[i] = str[i] - 32
			}
		}
	}
	return string(str)

}

// two
func ReverseRunes(s string) string {
	str := []rune(s)
	for i, j := 0, len(str)-1; i < j; i, j = i+1, j-1 {
		str[i], str[j] = str[j], str[i]
	}
	return string(str)
}

// three
func Scrub(s string, target rune) string {
	str := []rune(s)
	for i := 0; i < len(str); i++ {

		if i >= 0 && str[i] == target {

			str[i] = '*'
		}
	}
	return string(str)
}

func check(s string) bool {
	return strings.Contains(s, "amazing!")
}

func addarray(n []int) int {
	var result int
	for _, char := range n {
		result = char + result
	}
	return result
}

func findingindex(s []string) {
	for i, v := range s {
		fmt.Printf("index: %d value: %s\n", i, v)
	}
}

func Findindexingwithchar(n []int) int {
	var result int
	for i := 0; i < len(n); i++ {
		if n[i] == 30 {
			result = i
		}
	}
	return result

}

func callfunc() {
	annonymus()
}

func annonymus() {
	fmt.Println("my name is gabriel from an annonymous function!!")
}

func Pointer(s int) int {
	n := &s
	*n = 30
	return s
}

//struct

type Gabriel struct {
	city  string
	state string
}

type Preeq struct {
	name    string
	Gabriel Gabriel
}

func main() {
	Preeq1 := Preeq{name: "gabriel odeh", Gabriel: Gabriel{city: "otukpo", state: "benue"}}
	fmt.Println("name:", Preeq1.name)
	fmt.Println("city:", Preeq1.Gabriel.city)
	fmt.Println("state:", Preeq1.Gabriel.state)

	x := 10
	fmt.Println(Pointer(x))

	callfunc()

	fmt.Println(Findindexingwithchar([]int{10, 20, 30, 40}))
	findingindex([]string{"Apple", "Banana", "Cherry"})

	fmt.Println(addarray([]int{1, 2, 3, 4, 5}))
	fmt.Println(check("Golang is amazing!"))
	fmt.Println(Scrub("apple area banana", 'a'))

	result3 := "Go 🚀"
	fmt.Println(ReverseRunes(result3))

	result2 := "hello world"
	fmt.Println(AlternatingCase(result2))

	result1 := "learn2earn"
	fmt.Println(Upperlast(result1))

	result := "the name of my school is leef centre"
	fmt.Println(uppercase(result))

	 str := []string{"MY", "NAME", "IS", "BOLA", "(low,", "3)"}
	 fmt.Println(Lowercase(str))
}
