package main

import (
	"flag"
	"fmt"
)

func main() {
	namepointert := flag.String("name", "world!", "this will select it here")

	flag.Parse()

	fmt.Printf("Hello %s!\n", *namepointert)
	fmt.Println(flag.Args())
}
