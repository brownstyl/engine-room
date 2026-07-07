package main

import (
	"fmt"
	"os"
)

func Readfile(s string) string {
	data, err := os.ReadFile(s)
	if err != nil {
		fmt.Println("Oops, an error occured", err)
	}
	return string(data)
}

func Writefile(s string, content string) string {
	data := os.WriteFile(s, []byte(content), 0644)
	if data != nil {
		fmt.Println("error, reading file")
	}
	return ""
}

func main() {

	fmt.Println(Readfile("result.txt"))

	write := "my name is odeh gabriel, i promise you that i'll be good in this coding shit"
	store := "result.txt"
	fmt.Println(Writefile(store, write))
}
