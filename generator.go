package main

import (
	"crypto/rand"
	"math/big"
)

const (
	letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	numbers    = "0123456789"
	specials   = "!@#$%^&*()-_=+[]{}|;:,.<>?"
)

// Creates a cryptographically secure random password.
func GeneratePassword(length int, useSpecials bool) (string, error) {
	charSet := letters + numbers
	if useSpecials {
		charSet += specials
	}

	password := make([]byte, length)
	charSetLen := big.NewInt(int64(len(charSet)))

	for i := 0; i < length; i++ {
		// Securely generate a random index
		randomIndex, err := rand.Int(rand.Reader, charSetLen)
		if err != nil {
			return "", err
		}
		password[i] = charSet[randomIndex.Int64()]
	}

	return string(password), nil
}
