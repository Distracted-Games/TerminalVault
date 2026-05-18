package main

import (
	"encoding/json"
	"os"
)

const vaultFile = "vault.enc"

// Reads the file from the disk, decrypts it, and parses the JSON.
func LoadVault(masterPassword string) (*Vault, error) {
	data, err := os.ReadFile(vaultFile)
	if err != nil {
		if os.IsNotExist(err) {
			// If the file doesn't exist yet, return a brand new vault.
			return NewVault(), nil
		}
		return nil, err
	}

	plaintext, err := DecryptVault(data, masterPassword)
	if err != nil {
		return nil, err
	}

	var v Vault
	if err := json.Unmarshal(plaintext, &v); err != nil {
		return nil, err
	}

	return &v, nil
}

// Converts the vault back to JSON, encrypts it, and saves it to disk.
func SaveVault(v *Vault, masterPassword string) error {
	plaintext, err := json.Marshal(v)
	if err != nil {
		return err
	}

	ciphertext, err := EncryptVault(plaintext, masterPassword)
	if err != nil {
		return err
	}

	// 0600 permissions encure only the current user can read/write this file.
	return os.WriteFile(vaultFile, ciphertext, 0600)
}
