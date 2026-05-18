package main

import (
	"crypto/rand"
	"os"
	"os/exec"
)

// Creates a temporary file, opens it in the system editor, and returns the new content.
func OpenEditor(initialContent string) (string, error) {
	// Create a secure temporary file
	tempFile, err := os.CreateTemp("", "pmgr-note-*.txt")
	if err != nil {
		return "", err
	}
	tempFileName := tempFile.Name()
	
	// Ensure secure deletion happens no matter what
	defer secureDelete(tempFileName)

	if initialContent != "" {
		tempFile.WriteString(initialContent)
	}
	tempFile.Close() // Close so the editor process can access it

	editor := "nano"

	cmd := exec.Command(editor, tempFileName)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return "", err
	}

	updatedContent, err := os.ReadFile(tempFileName)
	if err != nil {
		return "", err
	}

	return string(updatedContent), nil
}

// Overwrites a file with random bytes before deleting it
func secureDelete(filename string) {
	info, err := os.Stat(filename)
	if err == nil {
		// Overwrite with random data to prevent recovery
		randomBytes := make([]byte, info.Size())
		rand.Read(randomBytes)
		os.WriteFile(filename, randomBytes, 0600)
	}
	os.Remove(filename)
}
