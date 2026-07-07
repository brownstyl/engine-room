package main

import (
	"fmt"
	"go-reloaded/engine"
	"os"
	"strconv"
	"strings"
)

func main() {
	if len(os.Args[0]) < 3 {
		fmt.Println("error, retry again")
		return
	}

	input := os.Args[1]
	output := os.Args[2]

	data, err := os.ReadFile(input)
	if err != nil {
		fmt.Println("error reading file", err)
		return
	}
	str := string(data)
	token := strings.Fields(str)

	for i := 0; i < len(token); i++ {
		v := token[i]

		switch v {
		case "(up)":
			if i > 0 {
				token[i-1] = engine.ToUpper(token[i-1])
				token = append(token[:i], token[i+1:]...)
			}

		case "(low)":
			if i > 0 {
				token[i-1] = engine.ToLower(token[i-1])
				token = append(token[:i], token[i+1:]...)
			}
		case "(hex)":
			if i > 0 {
				token[i-1] = engine.Hexdecimal(token[i-1])
				token = append(token[:i], token[i+1:]...)

			}
		case "(cap)":
			if i > 0 {
				token[i-1] = engine.Capitalizeword(token[i-1])
				token = append(token[:i], token[i+1:]...)
			}
		case "(bin)":
			if i > 0 {
				token[i-1] = engine.Binary(token[i-1])
				token = append(token[:i], token[i+1:]...)
			}

		}
		if strings.HasPrefix(v, "(up,") && i+1 < len(token) {
			matching := strings.TrimSuffix(token[i+1], ")")
			match, _ := strconv.Atoi(matching)
			engine.UppcaseString(token, i, match)
			token = append(token[:i], token[i+2:]...)
		}
		if strings.HasPrefix(v, "(low,") && i+1 < len(token) {
			numplay := strings.TrimSuffix(token[i+1], ")")
			data, _ := strconv.Atoi(numplay)
			engine.LowerString(token, i, data)
			token = append(token[:i], token[i+2:]...)
		}

		if strings.HasPrefix(v, "(cap,") && i+1 < len(token) {
			trimmping := strings.TrimSuffix(token[i+1], ")")
			numpy, _ := strconv.Atoi(trimmping)
			engine.CapitalizeString(token, i, numpy)
			token = append(token[:i], token[i+2:]...)
		}
	}
	son := strings.Join(token, " ")

	samsung := strings.Fields(son)
	vowel := "aeiouhAEIOUH"
	for i := 0; i < len(samsung); i++ {
		if samsung[i] == "a" || samsung[i] == "A" && strings.ContainsAny(vowel, string(samsung[i+1][0])) {
			if samsung[i] == "a" {
				samsung[i] = "an"

			} else {
				samsung[i] = "An"
			}
		} else {
			if samsung[i] == "an" || samsung[i] == "An" && !(strings.ContainsAny(vowel, string(samsung[i+1][0]))) {
				if samsung[i] == "an" {
					samsung[i] = "a"

				} else {
					samsung[i] = "A"
				}
			}
		}

	}
	love := strings.Join(samsung, " ")

	os.WriteFile(output, []byte(love), 0644)

}
