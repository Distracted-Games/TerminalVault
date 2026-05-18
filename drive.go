package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/drive/v3"
	"google.golang.org/api/option"
)

// Retrieve a token, saves the token, then returns the generated client.
func getClient(config *oauth2.Config) *oauth2.Token {
	tokFile := getPath("token.json")
	tok, err := tokenFromFile(tokFile)
	if err != nil {
		tok = getTokenFromWeb(config)
		saveToken(tokFile, tok)
	}
	return tok
}

// Request a token from the web, then returns the retrieved token.
func getTokenFromWeb(config *oauth2.Config) *oauth2.Token {
	authURL := config.AuthCodeURL("state-token", oauth2.AccessTypeOffline)
	fmt.Printf("Go to the following link in your browser then type the "+
		"authorization code: \n%v\n\nPaste code here: ", authURL)

	var authCode string
	if _, err := fmt.Scan(&authCode); err != nil {
		fmt.Printf("Unable to read authorization code %v", err)
		os.Exit(1)
	}

	tok, err := config.Exchange(context.TODO(), authCode)
	if err != nil {
		fmt.Printf("Unable to retrieve token from web %v", err)
		os.Exit(1)
	}
	return tok
}

func tokenFromFile(file string) (*oauth2.Token, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	tok := &oauth2.Token{}
	err = json.NewDecoder(f).Decode(tok)
	return tok, err
}

func saveToken(path string, token *oauth2.Token) {
	fmt.Printf("Saving credential file to: %s\n", path)
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		fmt.Printf("Unable to cache oauth token: %v", err)
		return
	}
	defer f.Close()
	json.NewEncoder(f).Encode(token)
}

// getDriveService initializes the Google Drive API client
func getDriveService() (*drive.Service, error) {
	ctx := context.Background()
	b, err := os.ReadFile(getPath("credentials.json"))
	if err != nil {
		return nil, fmt.Errorf("unable to read client secret file: %v", err)
	}

	config, err := google.ConfigFromJSON(b, drive.DriveFileScope)
	if err != nil {
		return nil, fmt.Errorf("unable to parse client secret file to config: %v", err)
	}

	client := config.Client(ctx, getClient(config))
	srv, err := drive.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		return nil, fmt.Errorf("unable to retrieve Drive client: %v", err)
	}
	return srv, nil
}

// getVaultFileID searches Drive for "vault.enc" and returns its ID
func getVaultFileID(srv *drive.Service) (string, error) {
	r, err := srv.Files.List().Q("name='vault.enc' and trashed=false").Fields("files(id, name)").Do()
	if err != nil {
		return "", err
	}
	if len(r.Files) > 0 {
		return r.Files[0].Id, nil
	}
	return "", nil
}

// PushVault uploads the local vault to Google Drive
func PushVault() {
	srv, err := getDriveService()
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	file, err := os.Open(getPath("vault.enc"))
	if err != nil {
		fmt.Println("Error opening local vault:", err)
		return
	}
	defer file.Close()

	fileID, err := getVaultFileID(srv)
	if err != nil {
		fmt.Println("Error searching Drive:", err)
		return
	}

	fmt.Println("🚀 Uploading vault to Google Drive...")

	if fileID == "" {
		// Create new file
		f := &drive.File{Name: "vault.enc"}
		_, err = srv.Files.Create(f).Media(file).Do()
		if err != nil {
			fmt.Println("Failed to create file on Drive:", err)
			return
		}
	} else {
		// Update existing file
		_, err = srv.Files.Update(fileID, nil).Media(file).Do()
		if err != nil {
			fmt.Println("Failed to update file on Drive:", err)
			return
		}
	}
	fmt.Println("✅ Successfully pushed to Google Drive!")
}

// PullVault downloads the vault from Google Drive
func PullVault() {
	srv, err := getDriveService()
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fileID, err := getVaultFileID(srv)
	if err != nil || fileID == "" {
		fmt.Println("Vault file not found on Google Drive. Have you pushed it yet?")
		return
	}

	fmt.Println("📥 Downloading vault from Google Drive...")

	res, err := srv.Files.Get(fileID).Download()
	if err != nil {
		fmt.Println("Error downloading file:", err)
		return
	}
	defer res.Body.Close()

	outFile, err := os.OpenFile(getPath("vault.enc"), os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		fmt.Println("Error creating local vault file:", err)
		return
	}
	defer outFile.Close()

	_, err = io.Copy(outFile, res.Body)
	if err != nil {
		fmt.Println("Error writing downloaded data:", err)
		return
	}
	fmt.Println("✅ Successfully pulled from Google Drive!")
}
