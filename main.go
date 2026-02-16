package main

import (
	//"bufio"
	"fmt"
	"os"
	"crypto/sha512"
)

func main() {
	// verify that a file was specified
	if len(os.Args) == 1 {
		fmt.Println("Usage:\ngo-hide <path-to-file>")
		return
	}
	
	// we get all the info
	content, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Printf("Coudn't read \"%v\".\n", os.Args[1])
		return
	}
	var key string
	fmt.Print("Key : ")
	fmt.Scanln(&key)
	
	// hashing the key
	hasher := sha512.New()
	hasher.Write([]byte(key))
	hashedKey := hasher.Sum(nil)
	
	// we cipher and write it down
	err = os.WriteFile(os.Args[1] + "_hide", xor_cipher(content, hashedKey), 0644)
	if err != nil {
		fmt.Printf("Couldn't create \"%v\"\n", os.Args[1] + "_hide")
		return
	}
	fmt.Printf("Successfully ciphered to \"%v\".\n", os.Args[1] + "_hide")
}


// functio for cipher/decipher using xor
func xor_cipher(toCipher []byte, key []byte) []byte {
	var ciphered []byte 
	for i := 0; i < len(toCipher); i++ {
		ciphered = append(ciphered, toCipher[i] ^ key[i % len(key)])
	}
	
	return ciphered
}