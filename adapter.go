package main

type Adapter interface {
	Initialize() error
	SyncFile(filePath string) error
	UnsyncFile(filePath string) error
}
