package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
)

type Block struct {
	iD       int
	data     string
	hash     string
	prevhash string
}

func (b *Block) GenerateBlock() {
	conv := strconv.Itoa(b.iD) + b.data + b.prevhash
	bytes := []byte(conv)

	hash := sha256.Sum256(bytes)
	b.hash = hex.EncodeToString(hash[:])
}

func main() {
	block := Block{
		iD:   1,
		data: "bob sent, 50 btc to juliet",
	}

	for i := 0; i < 5; i++ {
		son, _ := strconv.Atoi(block.data)

		if block.iD == i+0 {
			block.iD++
			son++
			son++
		}
		block.GenerateBlock()

		fmt.Printf("Result\n %v\n", block)
	}
}
