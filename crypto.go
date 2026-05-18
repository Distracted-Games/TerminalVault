package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"io"

	"golang.org/x/crypto/argon2"
)

const (
	saltSize = 16
	nonceSize = 12
	keySize = 32
)

// Uses Argon2id to turn your master password into a 256-bit encryption key.
func deriveKey(password []byte, salt []byte) []byte {
	// Parameters: time=1, memory=64MB, threads=4, keyLen=32
	return argon2.IDKey(password, salt, 1, 64*1024, 4, keySize)
}

// Securely encrypts the raw JSON byte array using the master password.
func EncryptVault(plaintext []byte, masterPassword string) ([]byte, error) {
	// Generate a random salt
	salt := make([]byte, saltSize)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return nil, err
	}

	// Derive key
	key := deriveKey([]byte(masterPassword), salt)

	// Create AES cipher
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	// Wrap block in Galois Counter Mode (GCM)
	aesgcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	// Generate random nonce
	nonce := make([]byte, nonceSize)
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	// Encrypt plaintext
	ciphertext := aesgcm.Seal(nil, nonce, plaintext, nil)

	// Construct final file payload: [Salt][Nonce][Ciphertext]
	payload := append(salt, nonce...)
	payload = append(payload, ciphertext...)

	return payload, nil
}

// Unlocks the payload using the master password.
func DecryptVault(payload []byte, masterPassword string) ([]byte, error) {
	if len(payload) < saltSize+nonceSize {
		return nil, errors.New("Invalid vault file: too short")
	}

	// Extract salt, nonce, and ciphertext
	salt := payload[:saltSize]
	nonce := payload[saltSize : saltSize+nonceSize]
	ciphertext := payload[saltSize+nonceSize:]

	// Derive key from the extracted salt and provided password
	key := deriveKey([]byte(masterPassword), salt)

	// Create cipher
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aesgcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	// Decrypt
	plaintext, err := aesgcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, errors.New("incorrect master password or corrupted vault")
	}

	return plaintext, nil
}
