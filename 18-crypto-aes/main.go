package main

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

func main() {
	// generate aes-256 key
	key := make([]byte, 32)

	if _, err := rand.Read(key); err != nil {
		panic(err)
	}

	// create cipher
	block, err := aes.NewCipher(key)
	if err != nil {
		panic(err)
	}

	// create gcm
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		panic(err)
	}

	// generate nonce
	// !!NOT USE TWO AND MORE TIMES WITH ONCE DATA!!
	nonce := make([]byte, gcm.NonceSize())

	if _, err := rand.Read(nonce); err != nil {
		panic(err)
	}

	plaintext := []byte("Hello, Computer B!")

	// encrypt
	ciphertext := gcm.Seal(nil, nonce, plaintext, nil)

	fmt.Println("Key: ", hex.EncodeToString(key))
	fmt.Println("Nonce: ", hex.EncodeToString(nonce))
	fmt.Println("Ciphertext: ", hex.EncodeToString(ciphertext))

	// decrypt
	decrypted, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		panic(err)
	}

	fmt.Println("Decrypted: ", decrypted)
	fmt.Println(bytes.Equal(plaintext, decrypted))

	// added 1 byte to ciphertext
	ciphertext[0] ^= 1

	fmt.Println("New ciphertext: ", ciphertext)

	decrypted, err = gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		fmt.Println("Err: ", err)
	}

	fmt.Println("New Dectypt: ", decrypted)
}
