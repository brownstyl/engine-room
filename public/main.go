package main

import (
	"fmt"
	"unicode/utf8"
)

func Converter() {

	var num int64

	for num = 1; num < 1024; num++ {

	}
	fmt.Println("when it was kilobyte:", num)
	meg := num * 1024

	fmt.Println("megabyte stage:", meg)
	gig := meg * 1024

	fmt.Println("when it became a gigabyte:", gig)
	bit32 := gig * 4
	fmt.Println("became a 32-bit storage", bit32)
	println("=========================kb:mb:gb=========================")
	kb := bit32 / 1024
	fmt.Println(kb, ":Kb")
	mb := kb / 1024
	fmt.Println(mb, ":Mb")
	gb := mb / 1024
	fmt.Println(gb, ":Gb")

	v := "my😀"
	s := []byte(v)
	f := 'y'

	on := utf8.EncodeRune(s, f)
	fmt.Println(on)
	println(string(s))
}

func main() {
	Converter()

}
