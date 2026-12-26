package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

func main() {
	key := make([]byte, 32)

	if _, err := rand.Read(key); err != nil {
		panic(err)
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		panic(err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		panic(err)
	}

	nonce := make([]byte, gcm.NonceSize())

	if _, err := rand.Read(nonce); err != nil {
		panic(err)
	}

	plaintext := []byte("Hello, computer B!")

	ciphertext := gcm.Seal(nil, nonce, plaintext, []byte("computer-A"))

	ciphertext[0] ^= 1
	decrypted, err := gcm.Open(nil, nonce, ciphertext, []byte("computer-A"))
	if err != nil {
		panic(err)
	}

	fmt.Println(string(decrypted))
	fmt.Println(hex.EncodeToString(ciphertext))

}
