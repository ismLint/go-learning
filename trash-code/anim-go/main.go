package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	target := "GOLANG"
	alphabet := "QWERTYUIOPASDFGHJKLZXCVBNM1234567890"
	current := []rune(target)

	for i := range current {
		for j := 0; j < 12; j++ {
			current[i] = rune(alphabet[rand.Intn(len(alphabet))])

			fmt.Printf("\r%s", string(current))
			time.Sleep(40 * time.Millisecond)
		}

		current[i] = rune(target[i])
		fmt.Printf("\r%s", string(current))
	}

	fmt.Println("\nSystem Ready")
}
