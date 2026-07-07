package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
)

func hashbyte(input string) []byte {
	str := []byte(input)

	return str
}

func main() {
	if len(os.Args) != 2 {
		return
	}

	operator := os.Args[1]

	slice := hashbyte(operator)

	hashed := sha256.Sum256(slice)
	fmt.Println(hashed)

	println()

	str := hex.EncodeToString(hashed[:])

	fmt.Println(str)

}
