package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

func main() {
	var key1 [32]byte
	var key2 [32]byte

	_, err := rand.Read(key1[:])
	if err != nil {
		panic(err)
	}

	_, err = rand.Read(key2[:])
	if err != nil {
		panic(err)
	}

	encoded1 := hex.EncodeToString(key1[:])
	encoded2 := hex.EncodeToString(key2[:])

	fmt.Printf("Encoded 1: %s\n", encoded1)
	fmt.Printf("Encoded 2: %s\n", encoded2)
	fmt.Printf("Key 1: %v\n", key1)
	fmt.Printf("Key 2: %v\n", key2)
	fmt.Println(key1 == key2)
}
