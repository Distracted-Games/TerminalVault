package main

import (
	"os"
	"path/filepath"
)

// Ensures files are loaded from the executable's directory, not the directory
// the user happens to be typing the command from. Used for Global call setup.
func getPath(filename string) string {
	exePath, err := os.Executable()
	if err != nil {
		// Fallback if the OS doesn't support finding the executable path.
		return filename
	}
	exeDir := filepath.Dir(exePath)
	return filepath.Join(exeDir, filename)
}
