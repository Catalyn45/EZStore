package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/drive/v3"
	"google.golang.org/api/option"
)

type GoogleDriveAdapter struct {
	service *drive.Service
	credentialsFileName string
}

func (self *GoogleDriveAdapter) Initialize() error {
	ctx := context.Background()

	b, err := os.ReadFile(self.credentialsFileName)
	if err != nil {
		log.Fatalf("Unable to read credentials file: %v", err)
		return err
	}

	config, err := google.ConfigFromJSON(b, drive.DriveFileScope)
	if err != nil {
		log.Fatalf("Unable to parse client secret: %v", err)
		return err
	}

	tok := &oauth2.Token{}
	err = jsonFromFile("token.json", tok)
	if err != nil {
		tok = getTokenFromWeb(config)
	}

	client := config.Client(context.Background(), tok)

	srv, err := drive.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		log.Fatalf("Unable to create Drive client: %v", err)
		return err
	}

	self.service = srv
	return nil
}

func getTokenFromWeb(config *oauth2.Config) *oauth2.Token {
	authURL := config.AuthCodeURL("state-token", oauth2.AccessTypeOffline)
	fmt.Printf("Go to the following link in your browser:\n%v\n", authURL)

	var authCode string
	fmt.Print("Enter authorization code: ")
	if _, err := fmt.Scan(&authCode); err != nil {
		log.Fatalf("Unable to read auth code: %v", err)
	}

	tok, err := config.Exchange(context.TODO(), authCode)
	if err != nil {
		log.Fatalf("Unable to retrieve token: %v", err)
	}
	return tok
}

func (self *GoogleDriveAdapter) SyncFile(path string) error {
	file, err := os.Open("example.txt")
	if err != nil {
		return err
	}
	defer file.Close()

	name := filepath.Base(path)

	driveFile := &drive.File{
		Name: name,
	}

	_, err = self.service.Files.Create(driveFile).Media(file).Do()
	if err != nil {
		return err
	}

	return nil
}

func (self *GoogleDriveAdapter) UnsyncFile(path string) error {
	return nil
}
