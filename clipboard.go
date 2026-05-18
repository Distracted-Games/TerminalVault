package main

import (
	"fmt"
	"time"

	"github.com/atotto/clipboard"
)

// Copies text to the clipboard, waits 30 seconds, then clears it.
func CopyAndClear(text string) error {
	err := clipboard.WriteAll(text)
	if err != nil {
		return fmt.Errorf("failed to write to clipboard: %v", err)
	}

	fmt.Println("\n✅ Password copied to clipboard!")
	fmt.Println("⌛ The clipboard will be automatically cleared in 30 seconds...")

	time.Sleep(30 * time.Second)

	// To avoid wiping something else the user copied during these 30 seconds,
	// we check if our password is still the current clipboard content.
	current, _ := clipboard.ReadAll()
	if current == text {
		clipboard.WriteAll("")
		fmt.Println("🧹 Clipboard cleared securely.")
	} else {
		fmt.Println("ℹ️ Clipboard was overwritten by user. Skipping clear.")
	}

	return nil
}
