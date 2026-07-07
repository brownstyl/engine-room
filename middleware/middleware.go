package main

import (
	"fmt"
)

func Logger(next func()) {
	fmt.Println("starting here at this poit...")
	next()
	fmt.Println("ending the starter here...")
}

func Hello() {
	fmt.Println("hello Brownstyl... i see you...")
}

func main() {
	Logger(Hello)
}
