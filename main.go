package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"syscall"

	"golang.org/x/term"
)

func getMasterPassword() string {
	// Check if the vault file exists yet and ask to create new master passwrod if not.
	if _, err := os.Stat(getPath("vault.enc")); os.IsNotExist(err) {
		fmt.Println("🛡️  No existing vault found. Let's set up your Master Password.")
		fmt.Println("   (Remember this! If you lose it, your data is gone forever.)")

		for {
			fmt.Print("Enter New Master Password: ")
			p1, _ := term.ReadPassword(int(syscall.Stdin))
			fmt.Println()

			fmt.Print("Confirm Master Password: ")
			p2, _ := term.ReadPassword(int(syscall.Stdin))
			fmt.Println()

			if string(p1) == string(p2) && len(p1) > 0 {
				return string(p1)
			}
			fmt.Println("❌ Passwords do not match or are empty. Please try again.\n")
		}
	}


	// Vault file exists, ask for password normally.
	fmt.Print("Enter Mster Password: ")
	bytePassword, err := term.ReadPassword(int(syscall.Stdin))
	if err != nil {
		fmt.Println("\nError reading password")
		os.Exit(1)
	}
	fmt.Println()
	return string(bytePassword)
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: pmgr <command> [arguments]")
		fmt.Println("Commands: add <site>, get <site>, gen, history <site>, remove <site>, note [edit|get|remove] <title>, sync [push|pull]")
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "gen":
		handleGen()
	case "add":
		if len(os.Args) < 3 {
			fmt.Println("Usage: pmgr add <site>")
			return
		}
		handleAdd(os.Args[2])
	case "get":
		if len(os.Args) < 3 {
			fmt.Println("Usage: pmgr get <site>")
			return
		}
		handleGet(os.Args[2])
	case "history":
		if len(os.Args) < 3 {
			fmt.Println("Usage: pmgr history <site>")
			return
		}
		handleHistory(os.Args[2])
	case "remove":
		if len(os.Args) < 3 {
			fmt.Println("Usage: pmgr remove <site>")
			return
		}
		handleRemove(os.Args[2])
	case "note":
		if len(os.Args) < 4 {
			fmt.Println("Usage: pmgr note [edit|get|remove] <title>")
			return
		}
		action := os.Args[2]
		title := os.Args[3]

		switch action {
		case "edit":
			handleNoteEdit(title)
		case "get":
			handleNoteGet(title)
		case "remove":
			handleNoteRemove(title)
		default:
			fmt.Println("Unknown note command. Use: edit, get, or remove")
		}
	case "sync":
		if len(os.Args) < 3 {
			fmt.Println("Usage: pmgr sync [push|pull]")
			return
		}
		action := os.Args[2]
		if action == "push" {
			PushVault()
		} else if action == "pull" {
			PullVault()
		} else {
			fmt.Println("Unknown sync command. Use: push or pull")
		}
	default:
		fmt.Println("Unkown command:", command)
	}
}

func handleGen() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Length (default 16): ")
	lengthStr, _ := reader.ReadString('\n')
	lengthStr = strings.TrimSpace(lengthStr)

	length := 16
	if lengthStr != "" {
		if l, err := strconv.Atoi(lengthStr); err == nil {
			length = l
		}
	}

	fmt.Print("Use special characters? (y/n, default y): ")
	specialStr, _ := reader.ReadString('\n')
	specialStr = strings.TrimSpace(specialStr)
	useSpecials := specialStr != "n" && specialStr != "N"

	pw, err := GeneratePassword(length, useSpecials)
	if err != nil {
		fmt.Println("Error generating password:", err)
		return
	}

	fmt.Println("\nGenerated Password:", pw)
}

func handleAdd(site string) {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Username: ")
	username, _ := reader.ReadString('\n')
	username = strings.TrimSpace(username)

	fmt.Print("Password (leave blank to auto-generate): ")
	bytePassword, _ := term.ReadPassword(int(syscall.Stdin))
	password := string(bytePassword)
	fmt.Println()

	if password == "" {
		fmt.Println("Auto-generating a secure 16-character password...")
		var err error
		password, err = GeneratePassword(16, true)
		if err != nil {
			fmt.Println("Error generating password:", err)
			return
		}
		fmt.Println("Generated Password:", password)
	}

	mp := getMasterPassword()
	vault, err := LoadVault(mp)
	if err != nil {
		fmt.Println("Failed to load vault. Incorrect master password?")
		return
	}

	vault.UpdatePassword(site, username, password)

	if err := SaveVault(vault, mp); err != nil {
		fmt.Println("Failed to save vault:", err)
		return
	}

	fmt.Printf("✅ Password for %s saved securely.\n", site)
}

func handleGet(site string) {
	mp := getMasterPassword()
	vault, err := LoadVault(mp)
	if err != nil {
		fmt.Println("Failed to load vault. Incorrect master password?")
		return
	}

	entry, exists := vault.Passwords[site]
	if !exists {
		fmt.Println("Mp password found for:", site)
		return
	}

	fmt.Println("Username: %s\n", entry.Username)
	CopyAndClear(entry.CurrentPassword)
}

func handleHistory(site string) {
	mp := getMasterPassword()
	vault, err := LoadVault(mp)
	if err != nil {
		fmt.Println("Failed to load vault. Incorrect master password?")
		return
	}

	entry, exists := vault.Passwords[site]
	if !exists {
		fmt.Println("No password found for:", site)
		return
	}

	fmt.Printf("\n--- Password History for %s ---\n", site)
	fmt.Printf("Last Changed: %s\n", entry.UpdatedAt)
	fmt.Printf("Current: %s\n", entry.CurrentPassword)

	if len(entry.History) == 0 {
		fmt.Println("History: No previous passwords stored.")
		return
	}

	fmt.Println("Previous Passwords (oldest to newest):")
	for i, pw := range entry.History {
		fmt.Printf("%d: %s\n", i+1, pw)
	}
}

func handleRemove(site string) {
	// Add a safety confirmation prompt
	reader := bufio.NewReader(os.Stdin)
	fmt.Printf("⚠️ Are you sure you want to completely remove the password for '%s'? (y/N): ", site)
	confirm, _ := reader.ReadString('\n')
	confirm = strings.TrimSpace(strings.ToLower(confirm))

	if confirm != "y" && confirm != "yes" {
		fmt.Println("Removal cancelled.")
		return
	}

	mp := getMasterPassword()
	vault, err := LoadVault(mp)
	if err != nil {
		fmt.Println("Failed to load vault. Incorrect master password?")
		return
	}

	// Attempt to remove
	if deleted := vault.RemovePassword(site); !deleted {
		fmt.Printf("No password found for: %s\n", site)
		return
	}

	// Save the newly updated vault to disk
	if err := SaveVault(vault, mp); err != nil {
		fmt.Println("Failed to save vault after removal:", err)
		return
	}

	fmt.Printf("🗑️ Password for %s removed securely.\n", site)
}

func handleNoteEdit(title string) {
	mp := getMasterPassword()
	vault, err := LoadVault(mp)
	if err != nil {
		fmt.Println("Failed to load vault.")
		return
	}

	// Check if note exists
	existingContent := ""
	if note, exists := vault.Notes[title]; exists {
		existingContent = note.Content
	}

	// Open editor
	fmt.Println("Opening editor... Save and close the editor when finished.")
	newContent, err := OpenEditor(existingContent)
	if err != nil {
		fmt.Println("Error opening editor:", err)
		return
	}

	vault.UpdateNote(title, newContent)

	if err := SaveVault(vault, mp); err != nil {
		fmt.Println("Failed to save note:", err)
		return
	}

	fmt.Printf("📝 Note '%s' saved securely.\n", title)
}

func handleNoteGet(title string) {
	mp := getMasterPassword()
	vault, err := LoadVault(mp)
	if err != nil {
		fmt.Println("Failed to load vault.")
		return
	}

	note, exists := vault.Notes[title]
	if !exists {
		fmt.Println("No note found with title:", title)
		return
	}

	fmt.Printf("\n--- Note: %s ---\n", title)
	fmt.Println(note.Content)
	fmt.Println("-------------------")
}

func handleNoteRemove(title string) {
	reader := bufio.NewReader(os.Stdin)
	fmt.Printf("⚠️ Are you sure you want to delete note '%s'? (y/N): ", title)
	confirm, _ := reader.ReadString('\n')
	confirm = strings.TrimSpace(strings.ToLower(confirm))

	if confirm != "y" && confirm != "yes" {
		fmt.Println("Removal cancelled.")
		return
	}

	mp := getMasterPassword()
	vault, err := LoadVault(mp)
	if err != nil {
		return
	}

	if deleted := vault.RemoveNote(title); !deleted {
		fmt.Printf("No note found for: %s\n", title)
		return
	}

	SaveVault(vault, mp)
	fmt.Printf("🗑️ Note '%s' removed.\n", title)
}
