package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
)

type MBlock struct {
	ID       int
	Data     string
	prevHash string
	Hash     string
}

type Blockchain struct {
	Blocks []MBlock
}

func HashingBlockContent(id int, data string, prevHash string) string {
	conv := strconv.Itoa(id) + data + prevHash

	bytes := []byte(conv)
	hash := sha256.Sum256(bytes)

	conv_to_str := hex.EncodeToString(hash[:])
	return conv_to_str
}

func (bc *Blockchain) AddBlocks(data string) {
	if len(bc.Blocks) == 0 {
		genesisBlock_creation := MBlock{
			ID:       0,
			Data:     "genesis block",
			prevHash: "",
			Hash:     HashingBlockContent(0, "genesis block", ""),
		}
		bc.Blocks = append(bc.Blocks, genesisBlock_creation)
	}

	prevHash := bc.Blocks[len(bc.Blocks)-1]

	new_id := prevHash.ID + 1
	newprevHash := prevHash.Hash
	newHash := HashingBlockContent(new_id, data, newprevHash)

	if len(bc.Blocks) != 0 {
		active_blockchain := MBlock{
			ID:       new_id,
			Data:     data,
			prevHash: newprevHash,
			Hash:     newHash,
		}
		bc.Blocks = append(bc.Blocks, active_blockchain)
	}
}

func main() {
	blockchain := Blockchain{}

	blockchain.AddBlocks("mary added $50 to her account")
	blockchain.AddBlocks("john withdraw $20 to his account")
	blockchain.AddBlocks("brown sent $700 to joseph")
	blockchain.AddBlocks("abraham invested $2000 to his account")

	for _, values := range blockchain.Blocks {
		println("======Bitcoin Transaction History====")
		fmt.Printf("ID:%d\n Transaction: %s\n PrevHash: %s\n Hash: %s\n\n", values.ID, values.Data, values.prevHash, values.Hash)
	}

}
