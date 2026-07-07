//The Problem: "The Secret Message Decoder"
//You are working on a security system that receives messages in a "shuffled" format. To decode the message, you must write a program that takes a single string input and performs the following manipulations:

//1...Remove all symbols (anything that is not a letter or a space).
//2...Reverse the entire string.
//3...Capitalize the first letter of every word, and make all other letters lowercase.

//Example Input:
//"324dEcOdE!23 tHe_mEsSaGe"
//Expected Output:
//"Message The Decode"

package main

import (
	"fmt"
	"strings"
	_ "strings"
)

func CleanString(s string) string {
	var res string
	//var result string
	//var own string

	for i := 0; i < len(s); i++ {
		if s[i] == '_' {
			res += " "

		}

		if s[i] >= 'a' && s[i] <= 'z' || s[i] >= 'A' && s[i] <= 'Z' || s[i] == ' ' {
			res += string(s[i])
		} else {

		}
	}

	ssn := strings.ToLower(res)
	m := strings.Fields(ssn)
	//m := []rune(ssn)
	for i, j := 0, len(m)-1; i < j; i, j = i+1, j-1 {
		m[i], m[j] = m[j], m[i]

	}
	str := strings.Join(m, " ")
	mm := strings.Title(str)

	return mm
}

func main() {
	str := "324dEcOdE!23 tHe_mEsSaGe"
	fmt.Println(CleanString(str))
}
