package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("enter a text here, strings only")

	name := bufio.NewReader(os.Stdin)
	input, _ := name.ReadString('\n')
	s := string(input)
	love := strings.TrimSpace(s)
	fmt.Println("your name is:",love)
	
	fmt.Println("enter your age:")
	data, _ := name.ReadString('\n')
	str, _ := strconv.Atoi(data)
		
   	 if str > 18 {
		fmt.Println("you're eligible")

	 }else if str < 18 {
		fmt.Println("Oops try again in the future")  
	 }
	 
}

