package main

import (
	"bytes"
	"crypto/ecdh"
	"crypto/rand"
	"fmt"
)

func main() {
	curve := ecdh.X25519()

	// Генерируем ключи Алисы
	alicePrivate, err := curve.GenerateKey(rand.Reader)
	if err != nil {
		panic(err)
	}
	alicePublic := alicePrivate.PublicKey()

	maloryPrivate, err := curve.GenerateKey(rand.Reader)
	if err != nil {
		panic(err)
	}
	maloryPublic := maloryPrivate.PublicKey()

	// Генерируем ключи Боба
	bobPrivate, err := curve.GenerateKey(rand.Reader)
	if err != nil {
		panic(err)
	}
	//bobPublic := bobPrivate.PublicKey()

	// Алиса вычисляет общий секрет
	aliceSecret, err := alicePrivate.ECDH(maloryPublic)
	if err != nil {
		panic(err)
	}

	// Боб вычисляет общий секрет
	bobSecret, err := bobPrivate.ECDH(alicePublic)
	if err != nil {
		panic(err)
	}

	// Проверяем, совпадают ли секреты
	fmt.Println("Secrets match:", bytes.Equal(aliceSecret, bobSecret))
}
