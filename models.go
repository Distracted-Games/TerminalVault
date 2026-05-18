package main

import "time"

// Represents the decrypted state of the password manager.
type Vault struct {
	Passwords	map[string]PasswordEntry	`json:"passwords"`
	Notes		map[string]NoteEntry		`json:"notes"`
}

type PasswordEntry struct {
	Username		string		`json:"username"`
	CurrentPassword	string		`json:"current_password"`
	History			[]string	`json:"history"` // Stores up to the last 3 passwords.
	UpdatedAt		time.Time	`json:"updated_at"`
}

type NoteEntry struct {
	Content		string		`json:"content"`
	UpdatedAt	time.Time	`json:"updated_at"`
}

// Initializes an empty vault.
func NewVault() *Vault {
	return &Vault{
		Passwords:	make(map[string]PasswordEntry),
		Notes: 		make(map[string]NoteEntry),
	}
}

// Handles the history rotation logic.
func (v Vault) UpdatePassword(site, username, newPassword string) {
	entry, exists := v.Passwords[site]

	if exists {
		// Push the current password into history
		entry.History = append(entry.History, entry.CurrentPassword)
		// Keep only the last 3 passwords in history
		if len(entry.History) > 3 {
			entry.History = entry.History[len(entry.History)-3:]
		}
	} else {
		entry.History = []string{}
	}

	entry.Username = username
	entry.CurrentPassword = newPassword
	entry.UpdatedAt = time.Now()

	v.Passwords[site] = entry
}

// Deletes an entry from the vault.
func (v *Vault) RemovePassword(site string) bool {
	if _, exists := v.Passwords[site]; exists {
		delete(v.Passwords, site)
		return true
	}
	return false
}

// Adds or updates a secure note
func (v *Vault) UpdateNote(title, content string) {
	v.Notes[title] = NoteEntry{
		Content: content,
		UpdatedAt: time.Now(),
	}
}

// Deletes a note.
func (v *Vault) RemoveNote(title string) bool {
	if _, exists := v.Notes[title]; exists {
		delete(v.Notes, title)
		return true
	}
	return false
}
