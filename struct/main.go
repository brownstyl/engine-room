package main

import (
	"fmt"
	"os"
	"strconv"
)

type Person struct {
	Name string
	Age  int
	City string
}



func main() {

	input := os.Args[1]
	ageinput, _ := strconv.Atoi(os.Args[2])

	cityinput := os.Args[3]

	p1 := Person{
		Name: input,
		Age:  ageinput,
		City: cityinput,
	}

	input = p1.Name
	ageinput = p1.Age
	cityinput = p1.City

	fmt.Printf("my name is %s, i'm %v years old, and i reside in %s", input, ageinput, cityinput)
}
